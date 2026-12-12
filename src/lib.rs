use std::collections::HashMap;
use std::fs;
use zed_extension_api::{self as zed, serde_json, settings::LspSettings, LanguageServerId, Result};

const SERVER_ID: &str = "cnab-lsp";

struct CnabExtension;

impl CnabExtension {
    fn language_server_binary_path(
        &self,
        language_server_id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<String> {
        let lsp_settings = LspSettings::for_worktree(language_server_id.as_ref(), worktree).ok();

        // 1. Explicit binary path configured in Zed settings.json (recommended on macOS when launched from Dock)
        if let Some(path) = lsp_settings
            .as_ref()
            .and_then(|s| s.binary.as_ref())
            .and_then(|b| b.path.clone())
        {
            return Ok(path);
        }

        // 2. Binary available on PATH (e.g., installed via `make install` -> ~/.local/bin/cnab-lsp or /usr/local/bin/cnab-lsp)
        if let Some(path) = worktree.which(SERVER_ID) {
            return Ok(path);
        }

        // 3. Local binary placed inside the extension's WASI work_dir (relative path only)
        let (platform, _) = zed::current_platform();
        let local_rel = match platform {
            zed::Os::Windows => "./cnab-lsp.exe",
            _ => "./cnab-lsp",
        };
        if fs::metadata(local_rel).map_or(false, |stat| stat.is_file()) {
            return Ok(local_rel.to_string());
        }

        Err(concat!(
            "Binário 'cnab-lsp' não encontrado no PATH.\n",
            "1) Execute `make install` na raiz da extensão zed-cnab (instala em ~/.local/bin/cnab-lsp).\n",
            "2) Se o Zed foi aberto pelo Dock/menu gráfico (sem ~/.local/bin no PATH), configure no settings.json:\n",
            "   \"lsp\": { \"cnab-lsp\": { \"binary\": { \"path\": \"/caminho/completo/para/cnab-lsp\" } } }"
        )
        .to_string())
    }
}

impl zed::Extension for CnabExtension {
    fn new() -> Self {
        Self
    }

    fn language_server_command(
        &mut self,
        language_server_id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<zed::Command> {
        let lsp_settings = LspSettings::for_worktree(language_server_id.as_ref(), worktree).ok();
        let command = self.language_server_binary_path(language_server_id, worktree)?;

        let args = lsp_settings
            .as_ref()
            .and_then(|s| s.binary.as_ref())
            .and_then(|b| b.arguments.clone())
            .unwrap_or_else(|| vec!["--stdio".to_string()]);

        // Merge user-configured binary.env ON TOP of worktree.shell_env() instead of wiping PATH/HOME.
        let mut env_map: HashMap<String, String> = worktree.shell_env().into_iter().collect();
        if let Some(user_env) = lsp_settings
            .as_ref()
            .and_then(|s| s.binary.as_ref())
            .and_then(|b| b.env.clone())
        {
            for (k, v) in user_env {
                env_map.insert(k, v);
            }
        }
        let env: Vec<(String, String)> = env_map.into_iter().collect();

        Ok(zed::Command { command, args, env })
    }

    fn language_server_initialization_options(
        &mut self,
        language_server_id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<Option<serde_json::Value>> {
        let settings = LspSettings::for_worktree(language_server_id.as_ref(), worktree).ok();
        if let Some(init) = settings
            .as_ref()
            .and_then(|s| s.initialization_options.clone())
        {
            return Ok(Some(init));
        }
        Ok(settings.and_then(|s| s.settings))
    }

    fn language_server_workspace_configuration(
        &mut self,
        language_server_id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<Option<serde_json::Value>> {
        let settings = LspSettings::for_worktree(language_server_id.as_ref(), worktree)
            .ok()
            .and_then(|s| s.settings);
        Ok(settings)
    }
}

zed::register_extension!(CnabExtension);
