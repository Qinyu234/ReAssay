package web

import "embed"

//go:embed index.html styles.css base.css chrome.css shell.css chrome-components.css workspace.css terminal.css tape.css tape-table.css brief-views.css composer.css configuration.css responsive.css app.js theme.js api.js state.js format.js dialogs.js dom.js focus.js disclosure.js decode.js decode_config.js decode_session.js mutations.js loader.js grep.js router.js session_switch.js render_lineage.js workspace_rules.js workspace_data.js event_data.js session_data.js assay_data.js render_edit_trace.js render_edit.js render_inspector.js render_brief_views.js render_brief.js render_assay.js
var assets embed.FS

func FS() embed.FS {
	return assets
}
