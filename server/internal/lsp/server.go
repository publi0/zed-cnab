package lsp

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// ServerVersion is the single source of truth for the cnab-lsp version reported via CLI and LSP initialize.
const ServerVersion = "1.2.2"

// Settings controls user-configurable behavior via Zed's lsp.cnab-lsp.settings.
type Settings struct {
	InlayHintsMode string `json:"inlayHintsMode"` // "summary" (default — preserves vertical column alignment), "key_fields", "all_fields", "off"
	ShowEndSummary bool   `json:"showEndSummary"` // Show end-of-line decoded summary
	ShowLineBadge  bool   `json:"showLineBadge"`  // Show fixed-width start-of-line record badge
	StrictASCII    bool   `json:"strictAscii"`    // Warn on accented/non-ASCII characters
	ForceLayout    string `json:"forceLayout"`    // "", "CNAB240", "CNAB400", "CNAB150", "CNAB750"
	ForceBank      string `json:"forceBank"`      // "", "001", "237", "341", "033", ...
	MaxDiagnostics int    `json:"maxDiagnostics"` // Cap published diagnostics on massive files (default 500)
}

func DefaultSettings() Settings {
	return Settings{
		InlayHintsMode: "summary",
		ShowEndSummary: true,
		ShowLineBadge:  true,
		StrictASCII:    true,
		MaxDiagnostics: 500,
	}
}

// Document is treated as immutable after creation; updates replace the map entry atomically under lock.
type Document struct {
	URI     string
	Version int
	Text    string
	Parsed  *cnab.ParsedFile
}

type clientCaps struct {
	pullDiagnostics       bool
	inlayHintRefresh      bool
	semanticTokensRefresh bool
	codeLensRefresh       bool
}

// Server implements the CNAB Language Server Protocol server.
type Server struct {
	transport   *Transport
	mu          sync.RWMutex
	docs        map[string]*Document
	settings    Settings
	caps        clientCaps
	initialized bool
	shutdown    bool
	exitCode    int
}

func NewServer(r io.Reader, w io.Writer) *Server {
	return &Server{
		transport: NewTransport(r, w),
		docs:      make(map[string]*Document),
		settings:  DefaultSettings(),
	}
}

// ExitCode returns the LSP-compliant process exit code (0 if shutdown preceded exit, 1 otherwise).
func (s *Server) ExitCode() int {
	return s.exitCode
}

// Run loops reading JSON-RPC messages until exit or EOF.
func (s *Server) Run() error {
	for {
		msg, err := s.transport.Read()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			if errors.Is(err, ErrParseJSON) {
				_ = s.transport.ReplyError(nil, -32700, "Parse error: "+err.Error())
				continue
			}
			return err
		}
		if s.handleMessage(msg) {
			return nil
		}
	}
}

func (s *Server) handleMessage(msg *RPCMessage) (shouldExit bool) {
	// Ignore responses from client to server-initiated requests (e.g. workspace/*/refresh).
	if msg.Method == "" {
		return false
	}

	if msg.Method == "exit" {
		if !s.shutdown {
			s.exitCode = 1
		}
		return true
	}

	// Per LSP 3.17 §3.1.2: requests after shutdown must fail with -32600 InvalidRequest.
	if s.shutdown {
		if hasRequestID(msg.ID) {
			_ = s.transport.ReplyError(msg.ID, -32600, "Server is shutting down")
		}
		return false
	}

	// Per LSP 3.17 §3.1.1: requests before initialize (except initialize/exit) fail with -32002 ServerNotInitialized.
	if !s.initialized && msg.Method != "initialize" {
		if hasRequestID(msg.ID) {
			_ = s.transport.ReplyError(msg.ID, -32002, "Server not initialized")
		}
		return false
	}

	switch msg.Method {
	case "initialize":
		s.initialized = true
		s.handleInitialize(msg)
	case "initialized":
		// Ready
	case "shutdown":
		s.shutdown = true
		_ = s.transport.Reply(msg.ID, nil)
	case "workspace/didChangeConfiguration":
		s.handleDidChangeConfiguration(msg.Params)
	case "workspace/executeCommand":
		s.handleExecuteCommand(msg)
	case "textDocument/didOpen":
		s.handleDidOpen(msg.Params)
	case "textDocument/didChange":
		s.handleDidChange(msg.Params)
	case "textDocument/didSave":
		s.handleDidSave(msg.Params)
	case "textDocument/didClose":
		s.handleDidClose(msg.Params)
	case "textDocument/hover":
		s.handleHover(msg)
	case "textDocument/inlayHint":
		s.handleInlayHint(msg)
	case "textDocument/documentSymbol":
		s.handleDocumentSymbol(msg)
	case "textDocument/semanticTokens/full":
		s.handleSemanticTokensFull(msg)
	case "textDocument/semanticTokens/range":
		s.handleSemanticTokensRange(msg)
	case "textDocument/documentHighlight":
		s.handleDocumentHighlight(msg)
	case "textDocument/selectionRange":
		s.handleSelectionRange(msg)
	case "textDocument/foldingRange":
		s.handleFoldingRange(msg)
	case "textDocument/codeAction":
		s.handleCodeAction(msg)
	case "textDocument/completion":
		s.handleCompletion(msg)
	case "textDocument/codeLens":
		s.handleCodeLens(msg)
	case "textDocument/diagnostic":
		s.handlePullDiagnostic(msg)
	case "textDocument/formatting":
		s.handleFormatting(msg)
	case "textDocument/definition":
		s.handleDefinition(msg)
	case "textDocument/references":
		s.handleReferences(msg)
	default:
		if hasRequestID(msg.ID) {
			_ = s.transport.ReplyError(msg.ID, -32601, "Method not found: "+msg.Method)
		}
	}
	return false
}

func hasRequestID(id json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(id))
	return trimmed != "" && trimmed != "null"
}

func (s *Server) handleInitialize(msg *RPCMessage) {
	var params struct {
		InitializationOptions json.RawMessage `json:"initializationOptions"`
		Capabilities          struct {
			TextDocument struct {
				Diagnostic json.RawMessage `json:"diagnostic"`
			} `json:"textDocument"`
			Workspace struct {
				InlayHint struct {
					RefreshSupport bool `json:"refreshSupport"`
				} `json:"inlayHint"`
				SemanticTokens struct {
					RefreshSupport bool `json:"refreshSupport"`
				} `json:"semanticTokens"`
				CodeLens struct {
					RefreshSupport bool `json:"refreshSupport"`
				} `json:"codeLens"`
			} `json:"workspace"`
		} `json:"capabilities"`
	}
	if len(msg.Params) > 0 {
		_ = json.Unmarshal(msg.Params, &params)
		if len(params.InitializationOptions) > 0 {
			s.applySettingsJSON(params.InitializationOptions)
		}
		s.mu.Lock()
		diagCap := strings.TrimSpace(string(params.Capabilities.TextDocument.Diagnostic))
		s.caps.pullDiagnostics = diagCap != "" && diagCap != "null"
		s.caps.inlayHintRefresh = params.Capabilities.Workspace.InlayHint.RefreshSupport
		s.caps.semanticTokensRefresh = params.Capabilities.Workspace.SemanticTokens.RefreshSupport
		s.caps.codeLensRefresh = params.Capabilities.Workspace.CodeLens.RefreshSupport
		s.mu.Unlock()
	}

	result := map[string]any{
		"serverInfo": map[string]any{
			"name":    "cnab-lsp",
			"version": ServerVersion,
		},
		"capabilities": map[string]any{
			"positionEncoding": "utf-16",
			"textDocumentSync": map[string]any{
				"openClose": true,
				"change":    1, // Full sync
				"save":      map[string]any{"includeText": true},
			},
			"hoverProvider":              true,
			"inlayHintProvider":          true,
			"documentSymbolProvider":     true,
			"documentHighlightProvider":  true,
			"selectionRangeProvider":     true,
			"foldingRangeProvider":       true,
			"documentFormattingProvider": true,
			"definitionProvider":         true,
			"referencesProvider":         true,
			"codeActionProvider": map[string]any{
				"codeActionKinds": []string{"quickfix", "source.fixAll"},
			},
			"completionProvider": map[string]any{
				"resolveProvider": false,
			},
			"codeLensProvider": map[string]any{
				"resolveProvider": false,
			},
			"executeCommandProvider": map[string]any{
				"commands": []string{"cnab.noop"},
			},
			"diagnosticProvider": map[string]any{
				"interFileDependencies": false,
				"workspaceDiagnostics":  false,
			},
			"semanticTokensProvider": map[string]any{
				"legend": map[string]any{
					"tokenTypes":     SemanticTokenTypes,
					"tokenModifiers": SemanticTokenModifiers,
				},
				"full":  true,
				"range": true,
			},
		},
	}
	_ = s.transport.Reply(msg.ID, result)
}

func (s *Server) handleExecuteCommand(msg *RPCMessage) {
	_ = s.transport.Reply(msg.ID, nil)
}

// applySettingsJSON resets to DefaultSettings() first so removed settings cleanly revert to defaults.
func (s *Server) applySettingsJSON(raw json.RawMessage) {
	next := DefaultSettings()
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err == nil && obj != nil {
		if nested, ok := obj["cnab"].(map[string]any); ok {
			obj = nested
		}
		if v, ok := obj["inlayHintsMode"].(string); ok {
			switch v {
			case "summary", "key_fields", "all_fields", "off":
				next.InlayHintsMode = v
			}
		}
		if v, ok := obj["showEndSummary"].(bool); ok {
			next.ShowEndSummary = v
		}
		if v, ok := obj["showLineBadge"].(bool); ok {
			next.ShowLineBadge = v
		}
		if v, ok := obj["strictAscii"].(bool); ok {
			next.StrictASCII = v
		}
		if v, ok := obj["forceLayout"].(string); ok {
			norm := cnab.NormalizeLayout(strings.ToUpper(strings.TrimSpace(v)))
			if norm != cnab.LayoutUnknown {
				next.ForceLayout = string(norm)
			}
		}
		if v, ok := obj["forceBank"].(string); ok {
			fb := strings.TrimSpace(v)
			if len(fb) == 3 && cnab.IsAllDigits(fb) {
				next.ForceBank = fb
			}
		}
		if v, ok := obj["maxDiagnostics"].(float64); ok && v >= 0 {
			next.MaxDiagnostics = int(v)
		}
	}

	s.mu.Lock()
	s.settings = next
	s.mu.Unlock()
}

func (s *Server) parseOptions() cnab.ParseOptions {
	s.mu.RLock()
	st := s.settings
	s.mu.RUnlock()
	return cnab.ParseOptions{
		ForceLayout: cnab.NormalizeLayout(st.ForceLayout),
		ForceBank:   st.ForceBank,
		StrictASCII: st.StrictASCII,
	}
}

func (s *Server) handleDidChangeConfiguration(raw json.RawMessage) {
	var params struct {
		Settings json.RawMessage `json:"settings"`
	}
	if err := json.Unmarshal(raw, &params); err == nil {
		s.applySettingsJSON(params.Settings)
	}

	opts := s.parseOptions()
	s.mu.Lock()
	caps := s.caps
	updated := make([]*Document, 0, len(s.docs))
	for uri, old := range s.docs {
		newDoc := &Document{
			URI:     old.URI,
			Version: old.Version,
			Text:    old.Text,
			Parsed:  cnab.Parse(old.Text, opts),
		}
		s.docs[uri] = newDoc
		updated = append(updated, newDoc)
	}
	s.mu.Unlock()

	for _, doc := range updated {
		s.publishDiagnosticsIfNeeded(doc)
	}
	if caps.inlayHintRefresh {
		_ = s.transport.SendRequest("workspace/inlayHint/refresh", nil)
	}
	if caps.semanticTokensRefresh {
		_ = s.transport.SendRequest("workspace/semanticTokens/refresh", nil)
	}
	if caps.codeLensRefresh {
		_ = s.transport.SendRequest("workspace/codeLens/refresh", nil)
	}
}

func (s *Server) handleDidOpen(raw json.RawMessage) {
	var params struct {
		TextDocument TextDocumentItem `json:"textDocument"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return
	}
	doc := &Document{
		URI:     params.TextDocument.URI,
		Version: params.TextDocument.Version,
		Text:    params.TextDocument.Text,
		Parsed:  cnab.Parse(params.TextDocument.Text, s.parseOptions()),
	}
	s.mu.Lock()
	s.docs[doc.URI] = doc
	s.mu.Unlock()
	s.publishDiagnosticsIfNeeded(doc)
}

func (s *Server) handleDidChange(raw json.RawMessage) {
	var params struct {
		TextDocument   VersionedTextDocumentIdentifier `json:"textDocument"`
		ContentChanges []struct {
			Range *Range `json:"range"`
			Text  string `json:"text"`
		} `json:"contentChanges"`
	}
	if err := json.Unmarshal(raw, &params); err != nil || len(params.ContentChanges) == 0 {
		return
	}

	s.mu.RLock()
	prev := s.docs[params.TextDocument.URI]
	s.mu.RUnlock()

	curText := ""
	if prev != nil {
		curText = prev.Text
	}
	for _, ch := range params.ContentChanges {
		if ch.Range == nil {
			curText = ch.Text
		} else {
			curText = applyIncrementalChange(curText, *ch.Range, ch.Text)
		}
	}

	var prevParsed *cnab.ParsedFile
	if prev != nil {
		prevParsed = prev.Parsed
	}
	newDoc := &Document{
		URI:     params.TextDocument.URI,
		Version: params.TextDocument.Version,
		Text:    curText,
		Parsed:  cnab.ParseWithPrev(curText, s.parseOptions(), prevParsed),
	}
	s.mu.Lock()
	s.docs[newDoc.URI] = newDoc
	s.mu.Unlock()
	s.publishDiagnosticsIfNeeded(newDoc)
}

func applyIncrementalChange(text string, rng Range, replacement string) string {
	lines := strings.Split(text, "\n")
	if rng.Start.Line < 0 || rng.Start.Line >= len(lines) || rng.End.Line < 0 || rng.End.Line >= len(lines) {
		return text
	}
	startLine := strings.TrimRight(lines[rng.Start.Line], "\r")
	endLine := strings.TrimRight(lines[rng.End.Line], "\r")
	startRune := utf16ToRuneCol(startLine, rng.Start.Character)
	endRune := utf16ToRuneCol(endLine, rng.End.Character)

	startRunes := []rune(startLine)
	endRunes := []rune(endLine)
	if startRune > len(startRunes) {
		startRune = len(startRunes)
	}
	if endRune > len(endRunes) {
		endRune = len(endRunes)
	}

	var b strings.Builder
	for i := 0; i < rng.Start.Line; i++ {
		b.WriteString(lines[i])
		b.WriteByte('\n')
	}
	b.WriteString(string(startRunes[:startRune]))
	b.WriteString(replacement)
	b.WriteString(string(endRunes[endRune:]))
	if strings.HasSuffix(lines[rng.End.Line], "\r") {
		b.WriteByte('\r')
	}
	for i := rng.End.Line + 1; i < len(lines); i++ {
		b.WriteByte('\n')
		b.WriteString(lines[i])
	}
	return b.String()
}

func (s *Server) handleDidSave(raw json.RawMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
		Text         *string                `json:"text"`
	}
	if err := json.Unmarshal(raw, &params); err != nil || params.Text == nil {
		return
	}
	opts := s.parseOptions()
	s.mu.Lock()
	prev := s.docs[params.TextDocument.URI]
	ver := 0
	if prev != nil {
		ver = prev.Version
	}
	newDoc := &Document{
		URI:     params.TextDocument.URI,
		Version: ver,
		Text:    *params.Text,
		Parsed:  cnab.Parse(*params.Text, opts),
	}
	s.docs[newDoc.URI] = newDoc
	s.mu.Unlock()
	s.publishDiagnosticsIfNeeded(newDoc)
}

func (s *Server) handleDidClose(raw json.RawMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return
	}
	s.mu.Lock()
	delete(s.docs, params.TextDocument.URI)
	pullOnly := s.caps.pullDiagnostics
	s.mu.Unlock()
	if !pullOnly {
		_ = s.transport.Notify("textDocument/publishDiagnostics", PublishDiagnosticsParams{
			URI:         params.TextDocument.URI,
			Diagnostics: []LSPDiagnostic{},
		})
	}
}

func (s *Server) getDoc(uri string) *Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.docs[uri]
}
