package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
)

const MaxMessageBytes = 64 << 20 // 64 MiB safety cap on incoming Content-Length

var ErrParseJSON = errors.New("json parse error")

// JSON-RPC 2.0 wire types.

type RPCMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCResponse guarantees `"result"` is ALWAYS serialized (including `"result": null` per JSON-RPC 2.0 §5).
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
}

type RPCErrorResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   *RPCError       `json:"error"`
}

type RPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type RPCNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Transport handles Content-Length framed JSON-RPC messages over stdio.
type Transport struct {
	r      *bufio.Reader
	w      io.Writer
	mu     sync.Mutex
	nextID int64
}

func NewTransport(r io.Reader, w io.Writer) *Transport {
	return &Transport{
		r: bufio.NewReaderSize(r, 64*1024),
		w: w,
	}
}

func (t *Transport) Read() (*RPCMessage, error) {
	contentLen := -1
	for {
		line, err := t.r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			if contentLen >= 0 {
				break
			}
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), "Content-Length") {
			n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil || n < 0 || n > MaxMessageBytes {
				return nil, fmt.Errorf("invalid Content-Length: %q", parts[1])
			}
			contentLen = n
		}
	}
	if contentLen < 0 {
		return nil, errors.New("missing Content-Length header")
	}
	body := make([]byte, contentLen)
	if _, err := io.ReadFull(t.r, body); err != nil {
		return nil, err
	}
	var msg RPCMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseJSON, err)
	}
	return &msg, nil
}

func (t *Transport) Write(msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, err := io.WriteString(t.w, header); err != nil {
		return err
	}
	_, err = t.w.Write(data)
	return err
}

func (t *Transport) Reply(id json.RawMessage, result any) error {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return t.Write(RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func (t *Transport) ReplyError(id json.RawMessage, code int, message string) error {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return t.Write(RPCErrorResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: message},
	})
}

func (t *Transport) Notify(method string, params any) error {
	return t.Write(RPCNotification{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	})
}

func (t *Transport) SendRequest(method string, params any) error {
	t.mu.Lock()
	t.nextID++
	id := t.nextID
	t.mu.Unlock()
	return t.Write(RPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	})
}

// LSP 3.17 core types.

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

type VersionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

type TextDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

type TextDocumentPositionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type Hover struct {
	Contents MarkupContent `json:"contents"`
	Range    *Range        `json:"range,omitempty"`
}

type LSPDiagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity,omitempty"`
	Code     string `json:"code,omitempty"`
	Source   string `json:"source,omitempty"`
	Message  string `json:"message"`
}

type PublishDiagnosticsParams struct {
	URI         string          `json:"uri"`
	Version     *int            `json:"version,omitempty"`
	Diagnostics []LSPDiagnostic `json:"diagnostics"`
}

type InlayHintParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Range        Range                  `json:"range"`
}

type InlayHint struct {
	Position     Position       `json:"position"`
	Label        string         `json:"label"`
	Kind         int            `json:"kind,omitempty"` // 1=Type, 2=Parameter
	Tooltip      *MarkupContent `json:"tooltip,omitempty"`
	PaddingLeft  bool           `json:"paddingLeft,omitempty"`
	PaddingRight bool           `json:"paddingRight,omitempty"`
}

type DocumentSymbol struct {
	Name           string           `json:"name"`
	Detail         string           `json:"detail,omitempty"`
	Kind           int              `json:"kind"`
	Range          Range            `json:"range"`
	SelectionRange Range            `json:"selectionRange"`
	Children       []DocumentSymbol `json:"children,omitempty"`
}

type SemanticTokens struct {
	Data []int `json:"data"`
}

type DocumentHighlight struct {
	Range Range `json:"range"`
	Kind  int   `json:"kind,omitempty"` // 1=Text, 2=Read, 3=Write
}

type SelectionRange struct {
	Range  Range           `json:"range"`
	Parent *SelectionRange `json:"parent,omitempty"`
}

type FoldingRange struct {
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
	Kind      string `json:"kind,omitempty"`
}

type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

type WorkspaceEdit struct {
	Changes map[string][]TextEdit `json:"changes,omitempty"`
}

type CodeAction struct {
	Title       string          `json:"title"`
	Kind        string          `json:"kind,omitempty"`
	Diagnostics []LSPDiagnostic `json:"diagnostics,omitempty"`
	IsPreferred bool            `json:"isPreferred,omitempty"`
	Edit        *WorkspaceEdit  `json:"edit,omitempty"`
}

type CompletionItem struct {
	Label         string         `json:"label"`
	Kind          int            `json:"kind,omitempty"`
	Detail        string         `json:"detail,omitempty"`
	Documentation *MarkupContent `json:"documentation,omitempty"`
	SortText      string         `json:"sortText,omitempty"`
	FilterText    string         `json:"filterText,omitempty"`
	TextEdit      *TextEdit      `json:"textEdit,omitempty"`
}

type CompletionList struct {
	IsIncomplete bool             `json:"isIncomplete"`
	Items        []CompletionItem `json:"items"`
}

type CodeLens struct {
	Range   Range    `json:"range"`
	Command *Command `json:"command,omitempty"`
}

type Command struct {
	Title     string `json:"title"`
	Command   string `json:"command"`
	Arguments []any  `json:"arguments,omitempty"`
}

// Fast-path UTF-16 <-> Rune offset conversion helpers (LSP 3.17 positions are UTF-16 code units).

func isASCIIString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func runeToUTF16Col(line string, runeCol int) int {
	if runeCol <= 0 {
		return 0
	}
	if isASCIIString(line) {
		if runeCol > len(line) {
			return len(line)
		}
		return runeCol
	}
	u16 := 0
	idx := 0
	for _, r := range line {
		if idx >= runeCol {
			break
		}
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1
		}
		u16 += w
		idx++
	}
	return u16
}

func utf16ToRuneCol(line string, u16Col int) int {
	if u16Col <= 0 {
		return 0
	}
	if isASCIIString(line) {
		if u16Col > len(line) {
			return len(line)
		}
		return u16Col
	}
	u16 := 0
	idx := 0
	for _, r := range line {
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1
		}
		// Never skip past a surrogate pair if u16Col lands in the middle of it.
		if u16+w > u16Col {
			return idx
		}
		u16 += w
		idx++
	}
	return idx
}

func makeLineRange(line string, lineNum, startRune, endRune int) Range {
	return Range{
		Start: Position{Line: lineNum, Character: runeToUTF16Col(line, startRune)},
		End:   Position{Line: lineNum, Character: runeToUTF16Col(line, endRune)},
	}
}

// markdownInlineCode wraps text in dynamic CommonMark backticks without mutating any backticks in s.
func markdownInlineCode(s string) string {
	maxRun := 0
	cur := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '`' {
			cur++
			if cur > maxRun {
				maxRun = cur
			}
		} else {
			cur = 0
		}
	}
	delim := strings.Repeat("`", maxRun+1)
	if len(s) > 0 && (s[0] == '`' || s[len(s)-1] == '`' || s[0] == ' ' || s[len(s)-1] == ' ') {
		return delim + " " + s + " " + delim
	}
	return delim + s + delim
}

// escapeMarkdownTableCell escapes pipes and newlines for safe CommonMark table cells.
func escapeMarkdownTableCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
