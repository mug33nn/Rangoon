import './style.css';

import {
  AddListener,
  CancelTask,
  Connect,
  DeleteDownload,
  Disconnect,
  Downloads,
  GeneratePayload,
  LoadWASMManifest,
  LogTerminalCommand,
  Proxies,
  QueueCommand,
  QueueDownload,
  QueueUpload,
  QueueMachOModule,
  QueueBOFModule,
  QueueDylibModule,
  QueueWASMModule,
  RemoveSession,
  Results,
  RunProxyCommand,
  SelectScriptFile,
  SetSessionNote,
  SetSessionTags,
  Snapshot,
  StartSocks,
  StopListener,
  StopSocks,
  SyncDownload,
  TaskLog,
  TerminalLog,
  UpdateListener
} from '../wailsjs/go/main/UIApp';
import { EventsOn, Quit } from '../wailsjs/runtime/runtime';

const DEFAULT_API_URL = 'https://127.0.0.1:9443';
const API_URL_STORAGE_KEY = 'rangoon.apiURL';
const THEME_STORAGE_KEY = 'rangoon.uiTheme';

function loadSavedAPIURL() {
  try {
    return localStorage.getItem(API_URL_STORAGE_KEY) || DEFAULT_API_URL;
  } catch {
    return DEFAULT_API_URL;
  }
}

function saveAPIURL(value) {
  const url = String(value || '').trim();
  if (!url) return;
  try {
    localStorage.setItem(API_URL_STORAGE_KEY, url);
  } catch {
    // Ignore storage failures; connection should still work.
  }
}

function loadUITheme() {
  try {
    const value = localStorage.getItem(THEME_STORAGE_KEY);
    if (value === 'dark' || value === 'light') return value;
    return 'light';
  } catch {
    return 'light';
  }
}

function saveUITheme(value) {
  const theme = value === 'light' ? 'light' : 'dark';
  try {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // Ignore storage failures; theme still applies for this run.
  }
}

function applyUITheme(value) {
  const theme = value === 'light' ? 'light' : 'dark';
  document.body.classList.toggle('theme-light', theme === 'light');
  document.body.dataset.theme = theme;
}

const ICONS = {
  home: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 11.5 12 4l9 7.5"/><path d="M5.5 10.5V20h5v-5h3v5h5v-9.5"/></svg>',
  server: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="16" height="5" rx="1.5"/><rect x="4" y="15" width="16" height="5" rx="1.5"/><path d="M7 9v6M17 9v6M8 6.5h.01M8 17.5h.01"/></svg>',
  view: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M2.5 12s3.5-6 9.5-6 9.5 6 9.5 6-3.5 6-9.5 6-9.5-6-9.5-6Z"/><circle cx="12" cy="12" r="2.8"/></svg>',
  payloads: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Z"/><path d="M12 12 4.5 7.8M12 12l7.5-4.2M12 12v8.5"/></svg>',
  listeners: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 13v-2a7 7 0 0 1 14 0v2"/><path d="M5 13h3v6H5a2 2 0 0 1-2-2v-2a2 2 0 0 1 2-2ZM19 13h-3v6h3a2 2 0 0 0 2-2v-2a2 2 0 0 0-2-2Z"/></svg>',
  modules: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="6" height="6" rx="1"/><rect x="14" y="4" width="6" height="6" rx="1"/><rect x="4" y="14" width="6" height="6" rx="1"/><rect x="14" y="14" width="6" height="6" rx="1"/></svg>',
  sessions: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="5" width="16" height="11" rx="1.5"/><path d="M9 20h6M12 16v4"/></svg>',
  help: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M9.7 9a2.6 2.6 0 0 1 4.8 1.4c0 1.8-2.5 2.2-2.5 4"/><path d="M12 18h.01"/></svg>',
  log: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 3h9l3 3v15H6z"/><path d="M15 3v4h4M8.5 11h7M8.5 15h7"/></svg>',
  settings: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 15.2a3.2 3.2 0 1 0 0-6.4 3.2 3.2 0 0 0 0 6.4Z"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.6v.2a2 2 0 1 1-4 0V21a1.7 1.7 0 0 0-1-1.6 1.7 1.7 0 0 0-1.9.3l-.1.1A2 2 0 1 1 4.2 17l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.6-1H2.8a2 2 0 1 1 0-4H3a1.7 1.7 0 0 0 1.6-1 1.7 1.7 0 0 0-.3-1.9l-.1-.1A2 2 0 1 1 7 4.2l.1.1a1.7 1.7 0 0 0 1.9.3h.1a1.7 1.7 0 0 0 .9-1.6v-.2a2 2 0 1 1 4 0V3a1.7 1.7 0 0 0 1 1.6 1.7 1.7 0 0 0 1.9-.3l.1-.1A2 2 0 1 1 19.8 7l-.1.1a1.7 1.7 0 0 0-.3 1.9v.1a1.7 1.7 0 0 0 1.6.9h.2a2 2 0 1 1 0 4H21a1.7 1.7 0 0 0-1.6 1Z"/></svg>'
};

const state = {
  connected: false,
  selectedSession: '',
  snapshot: {},
  events: [],
  consoles: new Map(),
  restoredConsoles: new Set(),
  hiddenSessions: new Set(),
  sessionColors: loadSessionColors(),
  scriptModules: loadScriptModules(),
  playbooks: loadPlaybooks(),
  selectedPlaybook: '',
  editingPlaybook: '',
  activePlaybookRun: null,
  activeBottomTab: 'event-log',
  editingListener: '',
  selectedListener: '',
  selectedScriptModule: '',
  downloads: [],
  selectedDownload: '',
  proxies: [],
  proxyError: '',
  selectedProxy: '',
  proxyTerminal: [],
  jobs: [],
  selectedJob: '',
  exitingSessions: new Map(),
  sessionCWD: new Map(),
  pendingTaskCommands: new Map(),
  contextSession: '',
  loginDismissed: false,
  operatorName: '',
  commandHistories: new Map(),
  commandContext: '',
  commandHistoryIndex: -1,
  commandDraft: '',
  commandDrafts: new Map(),
  sessionOrder: new Map(),
  nextSessionOrder: 1,
  uiTheme: loadUITheme()
};

applyUITheme(state.uiTheme);

document.querySelector('#app').innerHTML = `
  <div id="login-modal" class="modal-backdrop">
    <form id="login-form" class="dialog login-dialog">
      <div class="dialog-header">
        <h1>Connect to Rangoon</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="login-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="login-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="login-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Authenticate to the operator API with URL, CA certificate, and password.</p>
      <label>API URL <input id="api-url" value="${loadSavedAPIURL()}"></label>
      <label>CA cert <input id="ca-file" value="../server-state/server.crt"></label>
      <label>Password <input id="password" type="password" placeholder="operator password" autofocus></label>
      <label>Client name <input id="client-name" value="rangoon-ui"></label>
      <details>
        <summary>Advanced: token auth</summary>
        <p>Token file is optional. Leave it empty when using password login.</p>
        <label>Token file <input id="token-file" placeholder="../server-state/operator-token"></label>
      </details>
      <div id="login-status" class="dialog-status"></div>
      <div class="dialog-actions">
        <button type="submit">Connect</button>
      </div>
    </form>
  </div>

  <div id="listener-modal" class="modal-backdrop hidden">
    <form id="listener-form" class="dialog action-dialog">
      <div class="dialog-header">
        <h1 id="listener-dialog-title">Add Listener</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="listener-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="listener-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="listener-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Create or edit a server-side listener job.</p>
      <div class="form-grid">
        <label>Name <input id="listener-name" value="lab-https"></label>
        <label>Type
          <select id="listener-type">
            <option>https-beacon</option>
            <option>https-mtls-beacon</option>
            <option>websocket-tls</option>
            <option>quic</option>
            <option>tcp-beacon</option>
          </select>
        </label>
        <label>Bind <input id="listener-bind" value=":8443"></label>
        <label>Public URL <input id="listener-url" value="https://127.0.0.1:8443"></label>
      </div>
      <div id="listener-edit-note" class="dialog-note hidden">
        Saving changes restarts this listener automatically so the updated bind/profile can take effect.
      </div>
      <div id="listener-status" class="dialog-status"></div>
      <div class="dialog-actions">
        <button type="button" data-modal-close="listener-modal">Cancel</button>
        <button type="submit" id="listener-submit">Add Listener</button>
      </div>
    </form>
  </div>

  <div id="payload-modal" class="modal-backdrop hidden">
    <form id="payload-form" class="dialog action-dialog">
      <div class="dialog-header">
        <h1>Generate Payload</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="payload-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="payload-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="payload-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Build a lab agent from a selected listener profile.</p>
      <div class="form-grid">
        <label>Listener <select id="payload-listener"></select></label>
        <label>OS
          <select id="payload-os">
            <option value="darwin">macOS / darwin</option>
            <option value="linux">Linux</option>
          </select>
        </label>
        <label>Arch
          <select id="payload-arch">
            <option>arm64</option>
            <option>amd64</option>
          </select>
        </label>
        <label>Sleep <input id="payload-sleep" value="30"></label>
        <label>Jitter % <input id="payload-jitter" value="20"></label>
        <label>Out dir <input id="payload-out" value="out"></label>
        <label>Payload name <input id="payload-name" placeholder="rangoon-darwin-arm64"></label>
      </div>
      <pre id="generate-output" class="small-output"></pre>
      <div class="dialog-actions">
        <button type="button" data-modal-close="payload-modal">Close</button>
        <button type="submit">Generate</button>
      </div>
    </form>
  </div>

  <div id="session-modal" class="modal-backdrop hidden">
    <form id="session-form" class="dialog action-dialog small-dialog">
      <div class="dialog-header">
        <h1>Session Note / Tags</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="session-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="session-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="session-modal" aria-label="Close">×</button>
        </div>
      </div>
      <div id="selected-session" class="selected-session">none</div>
      <label>Note <input id="session-note"></label>
      <label>Tags <input id="session-tags" placeholder="lab, macos"></label>
      <div id="session-status" class="dialog-status"></div>
      <div class="dialog-actions">
        <button type="button" data-modal-close="session-modal">Cancel</button>
        <button type="submit">Save</button>
      </div>
    </form>
  </div>

  <div id="settings-modal" class="modal-backdrop hidden">
    <form id="settings-form" class="dialog action-dialog small-dialog">
      <div class="dialog-header">
        <h1>Themes</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="settings-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="settings-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="settings-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Choose the local Rangoon UI color theme.</p>
      <label>Theme
        <select id="theme-select">
          <option value="dark">Dark Gold</option>
          <option value="light">Classic Light</option>
        </select>
      </label>
      <div id="settings-status" class="dialog-status"></div>
      <div class="dialog-actions">
        <button type="button" data-modal-close="settings-modal">Cancel</button>
        <button type="submit">Save</button>
      </div>
    </form>
  </div>

  <div id="help-modal" class="modal-backdrop hidden">
    <section class="dialog action-dialog">
      <div class="dialog-header">
        <h1>Rangoon Help</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="help-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="help-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="help-modal" aria-label="Close">×</button>
        </div>
      </div>
      <div class="help-doc">
        <h2>Version</h2>
        <p>Rangoon UI v0.1 desktop operator client.</p>

        <h2>Sessions vs Session</h2>
        <p><strong>Sessions</strong> is the main table. It shows all visible connected agents.</p>
        <p><strong>Session</strong> is actions for the selected row: note, tags, color, remove, and exit.</p>

        <h2>Workflow</h2>
        <ol>
          <li>Connect to the operator API.</li>
          <li>Create a listener from <strong>Listeners</strong>.</li>
          <li>Generate a payload from <strong>Payloads</strong>.</li>
          <li>Select a session row.</li>
          <li>Type commands in the bottom <code>beacon&gt;</code> console.</li>
        </ol>

        <h2>Console help</h2>
        <pre>beacon&gt; help
	beacon&gt; help both
	beacon&gt; help macos
	beacon&gt; help native
	beacon&gt; modules
	beacon&gt; tasks
	beacon&gt; jobs
	beacon&gt; jobkill t3</pre>
      </div>
    </section>
  </div>

  <div id="script-help-modal" class="modal-backdrop hidden">
    <section class="dialog action-dialog">
      <div class="dialog-header">
        <h1 id="script-help-title">Script Help</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="script-help-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="script-help-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="script-help-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Load script definitions here. Run loaded script commands from a Beacon terminal with arguments.</p>
      <pre id="script-help-content" class="script-help-doc"></pre>
      <div class="dialog-actions">
        <button type="button" data-modal-close="script-help-modal">Close</button>
      </div>
    </section>
  </div>

  <div id="playbook-modal" class="modal-backdrop hidden">
    <form id="playbook-form" class="dialog action-dialog">
      <div class="dialog-header">
        <h1 id="playbook-dialog-title">New Playbook</h1>
        <div class="window-controls">
          <button type="button" data-modal-minimize="playbook-modal" aria-label="Minimize">−</button>
          <button type="button" data-modal-maximize="playbook-modal" aria-label="Maximize">□</button>
          <button type="button" data-modal-close="playbook-modal" aria-label="Close">×</button>
        </div>
      </div>
      <p class="dialog-subtitle">Create a simple command list. Run it against the selected session; output stays in the normal Beacon terminal.</p>
      <div class="form-grid">
        <label>Name <input id="playbook-name" placeholder="basic-host-check"></label>
        <label>Delay between commands
          <input id="playbook-delay" type="number" min="0" step="0.5" value="0" placeholder="seconds">
        </label>
        <label>On error
          <select id="playbook-on-error">
            <option value="stop">Stop playbook</option>
            <option value="continue">Skip error and go next</option>
          </select>
        </label>
      </div>
      <div class="playbook-editor-head">
        <strong>Commands</strong>
        <button type="button" id="playbook-add-step">Add Command</button>
      </div>
      <div id="playbook-steps" class="playbook-steps"></div>
      <div id="playbook-status" class="dialog-status"></div>
      <div class="dialog-actions">
        <button type="button" data-modal-close="playbook-modal">Cancel</button>
        <button type="submit">Save Playbook</button>
      </div>
    </form>
  </div>

  <div id="session-menu" class="context-menu hidden">
    <button data-session-action="interact">Interact</button>
    <button data-session-action="note">Note / Tags</button>
    <div class="context-section">Color</div>
    <button data-session-color="none">Clear color</button>
    <button data-session-color="red">Red</button>
    <button data-session-color="yellow">Yellow</button>
    <button data-session-color="green">Green</button>
    <button data-session-color="blue">Blue</button>
    <button data-session-color="purple">Purple</button>
    <div class="context-section">Control</div>
    <button data-session-action="exit">Exit</button>
    <button data-session-action="remove">Remove</button>
  </div>

  <div id="terminal-menu" class="context-menu hidden">
    <button data-terminal-action="copy-selection">Copy Selection</button>
    <button data-terminal-action="copy-tab">Copy Tab Output</button>
    <button data-terminal-action="clear-tab">Clear Tab</button>
  </div>

  <div id="command-input-menu" class="context-menu hidden">
    <button data-input-action="cut">Cut</button>
    <button data-input-action="copy">Copy</button>
    <button data-input-action="paste">Paste</button>
    <button data-input-action="select-all">Select All</button>
  </div>

  <div class="shell">
    <header class="brand-header">
      <div class="brand-lockup">
        <img src="/brand/rangoon-wordmark-ui.png" alt="Rangoon - Command & Control Framework">
      </div>
      <img class="brand-skyline" src="/brand/rangoon-skyline-ui.png" alt="">
    </header>

    <header class="menubar">
      <nav>
        <div class="menu-item menu-home">
          <button type="button" data-action="focus-sessions"><span class="nav-icon">${ICONS.home}</span><span>Rangoon</span></button>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.server}</span><span>Server</span></button>
          <div class="menu-dropdown">
            <button data-action="open-login">Connect</button>
            <button data-action="disconnect">Disconnect</button>
            <button data-action="refresh">Refresh</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.view}</span><span>View</span></button>
          <div class="menu-dropdown">
            <button data-action="open-downloads">Downloads</button>
            <button data-action="open-proxies">Proxy Pivots</button>
            <button data-action="open-jobs">Jobs</button>
            <button data-action="open-listeners">Listeners</button>
            <button data-action="open-wasm-modules">Scripts</button>
            <button data-action="open-settings">Themes</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.payloads}</span><span>Payloads</span></button>
          <div class="menu-dropdown">
            <button data-action="open-payloads">Generate Payload</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.listeners}</span><span>Listeners</span></button>
          <div class="menu-dropdown">
            <button data-action="open-listeners">Manage Listeners</button>
            <button data-action="listener-new">Add Listener</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.modules}</span><span>Modules</span></button>
          <div class="menu-dropdown">
            <button data-action="open-wasm-modules">Script Manager</button>
            <button data-action="wasm-load">Load Script</button>
            <button data-action="open-playbooks">Playbooks</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.sessions}</span><span>Sessions</span></button>
          <div class="menu-dropdown">
            <button data-action="focus-sessions">Show Sessions</button>
            <button data-action="open-session-meta">Note / Tags</button>
            <button data-action="exit-selected">Exit Selected</button>
            <button data-action="remove-selected">Remove Selected</button>
          </div>
        </div>
        <div class="menu-item">
          <button type="button"><span class="nav-icon">${ICONS.help}</span><span>Help</span></button>
          <div class="menu-dropdown">
            <button data-action="help">Rangoon Help</button>
          </div>
        </div>
      </nav>
      <span id="connection-status" class="status">Disconnected</span>
    </header>

    <main class="workspace">
      <section class="sessions-panel">
        <div class="panel-title">
          <span><span class="panel-icon">${ICONS.sessions}</span> Sessions</span>
          <span id="session-count">0</span>
        </div>
        <div class="table-wrap">
          <table class="grid" id="sessions-table">
            <thead>
              <tr>
                <th class="state-col"></th>
                <th>External</th>
                <th>Internal</th>
                <th>Listener</th>
                <th>User</th>
                <th>Computer</th>
                <th>Note</th>
                <th>Process</th>
                <th>PID</th>
                <th>Arch</th>
                <th>Last</th>
                <th>Sleep</th>
              </tr>
            </thead>
            <tbody></tbody>
          </table>
        </div>
      </section>
    </main>

    <div id="splitter" class="splitter" title="Drag to resize the bottom console"></div>

    <section class="bottom">
      <div class="tabs" id="bottom-tabs">
        <button class="active" data-tab="event-log"><span class="tab-icon">${ICONS.log}</span><span>Event Log</span></button>
      </div>
      <div class="bottom-content">
        <pre id="event-log" class="terminal"></pre>
        <section id="listener-panel" class="listener-panel hidden">
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>name</th>
                  <th>payload</th>
                  <th>host</th>
                  <th>port</th>
                  <th>bindto</th>
                  <th>status</th>
                  <th>profile</th>
                </tr>
              </thead>
              <tbody id="listener-table-body"></tbody>
            </table>
          </div>
          <div id="listener-panel-status" class="panel-status"></div>
          <div class="listener-panel-actions">
            <button data-listener-panel-action="add" type="button">Add</button>
            <button data-listener-panel-action="edit" type="button">Edit</button>
            <button data-listener-panel-action="remove" type="button">Remove</button>
            <button data-listener-panel-action="help" type="button">Help</button>
          </div>
        </section>
        <section id="wasm-panel" class="wasm-panel hidden">
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>command</th>
                  <th>type</th>
                  <th>module</th>
                  <th>path</th>
                  <th>last action</th>
                </tr>
              </thead>
              <tbody id="wasm-table-body"></tbody>
            </table>
          </div>
          <div class="listener-panel-actions">
            <button data-wasm-panel-action="load" type="button">Load</button>
            <button data-wasm-panel-action="unload" type="button">Unload</button>
            <button data-wasm-panel-action="reload" type="button">Reload</button>
            <button data-wasm-panel-action="help" type="button">Script Help</button>
          </div>
        </section>
        <section id="playbook-panel" class="playbook-panel hidden">
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>name</th>
                  <th>commands</th>
                  <th>options</th>
                  <th>last run</th>
                </tr>
              </thead>
              <tbody id="playbook-table-body"></tbody>
            </table>
          </div>
          <div id="playbook-panel-status" class="panel-status"></div>
          <div class="listener-panel-actions">
            <button data-playbook-panel-action="new" type="button">New</button>
            <button data-playbook-panel-action="edit" type="button">Edit</button>
            <button data-playbook-panel-action="delete" type="button">Delete</button>
            <button data-playbook-panel-action="run" type="button">Run</button>
            <button data-playbook-panel-action="help" type="button">Help</button>
          </div>
        </section>
        <section id="downloads-panel" class="downloads-panel hidden">
          <div class="panel-title">Downloads</div>
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>host</th>
                  <th>name</th>
                  <th>path</th>
                  <th>operator</th>
                  <th>progress</th>
                  <th>chunks</th>
                  <th>status</th>
                  <th>time</th>
                </tr>
              </thead>
              <tbody id="downloads-table-body"></tbody>
            </table>
          </div>
          <div class="listener-panel-actions">
            <button data-download-panel-action="sync" type="button">Sync Files</button>
            <button data-download-panel-action="delete" type="button">Delete Files</button>
            <button data-download-panel-action="help" type="button">Help</button>
          </div>
        </section>
        <section id="proxies-panel" class="listener-panel hidden">
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>user</th>
                  <th>computer</th>
                  <th>pid</th>
                  <th>type</th>
                  <th>bind</th>
                  <th>destination</th>
                  <th>session</th>
                  <th>status</th>
                </tr>
              </thead>
              <tbody id="proxies-table-body"></tbody>
            </table>
          </div>
          <div class="listener-panel-actions">
            <button data-proxy-panel-action="terminal" type="button">Terminal</button>
            <button data-proxy-panel-action="stop" type="button">Stop</button>
            <button data-proxy-panel-action="refresh" type="button">Refresh</button>
            <button data-proxy-panel-action="help" type="button">Help</button>
          </div>
        </section>
        <section id="jobs-panel" class="listener-panel hidden">
          <div class="listener-table-wrap">
            <table class="listener-grid">
              <thead>
                <tr>
                  <th>session</th>
                  <th>host</th>
                  <th>task</th>
                  <th>state</th>
                  <th>age</th>
                  <th>operator</th>
                  <th>command</th>
                </tr>
              </thead>
              <tbody id="jobs-table-body"></tbody>
            </table>
          </div>
          <div class="listener-panel-actions">
            <button data-jobs-panel-action="refresh" type="button">Refresh</button>
            <button data-jobs-panel-action="cancel" type="button">Cancel Queued</button>
            <button data-jobs-panel-action="exit" type="button">Exit Session</button>
            <button data-jobs-panel-action="help" type="button">Help</button>
          </div>
        </section>
      </div>
      <div class="session-bar" id="session-bar">no session selected</div>
      <form id="command-form" class="command-line">
        <span id="command-prompt">beacon&gt;</span>
        <input id="command-input" autocomplete="off" autocapitalize="none" autocorrect="off" spellcheck="false" enterkeyhint="send">
      </form>
    </section>

    <footer class="app-footer">
      <span>Rangoon - Command &amp; Control Framework</span>
    </footer>
  </div>
`;

const $ = (id) => document.getElementById(id);

function valueOf(obj, ...keys) {
  for (const key of keys) {
    if (obj && obj[key] !== undefined && obj[key] !== null) return obj[key];
  }
  return '';
}

function escapeHTML(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

function shortID(id) {
  return id ? String(id).slice(0, 12) : '';
}

function formatAgo(raw) {
  const ts = raw ? new Date(raw) : null;
  if (!ts || Number.isNaN(ts.getTime())) return '-';
  const seconds = Math.max(0, Math.round((Date.now() - ts.getTime()) / 1000));
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
  return `${Math.round(seconds / 3600)}h`;
}

function parseJitterFraction(value) {
  const raw = String(value || '').trim().replace(/%$/, '');
  if (!raw) return 0;
  const n = Number(raw);
  if (Number.isNaN(n) || n < 0) return 0;
  if (raw.includes('.') && n <= 1) return n;
  if (n > 1) return n / 100;
  return n;
}

function formatSleepSetting(meta) {
  const sleep = Number(valueOf(meta, 'sleep_seconds', 'SleepSec', 'SleepSeconds'));
  const jitter = valueOf(meta, 'jitter', 'Jitter');
  if (!sleep || Number.isNaN(sleep)) return '-';
  const jitterFraction = parseJitterFraction(jitter);
  const sleepText = `${sleep}s`;
  if (!jitterFraction) return sleepText;
  return `${sleepText} (${Math.round(jitterFraction * 100)}% jitter)`;
}

function sessionAddresses(raw) {
  const result = { external: '-', internal: '-' };
  const addrs = String(raw || '')
    .split(',')
    .map((item) => item.trim())
    .map((item) => item.split('/')[0])
    .filter(Boolean)
    .filter((ip) => ip !== '127.0.0.1' && ip !== '::1' && !ip.toLowerCase().startsWith('fe80:'));

  for (const ip of addrs) {
    if (isPrivateAddress(ip)) {
      if (result.internal === '-') result.internal = ip;
    } else if (result.external === '-') {
      result.external = ip;
    }
  }

  if (result.internal === '-' && addrs.length) result.internal = addrs[0];
  return result;
}

function isPrivateAddress(ip) {
  if (ip.startsWith('10.')) return true;
  if (ip.startsWith('192.168.')) return true;
  const match = ip.match(/^172\.(\d+)\./);
  if (match) {
    const second = Number(match[1]);
    if (second >= 16 && second <= 31) return true;
  }
  if (ip.toLowerCase().startsWith('fc') || ip.toLowerCase().startsWith('fd')) return true;
  return false;
}

function visibleSessionsFromSnapshot() {
  const snap = state.snapshot || {};
  const allSessions = valueOf(snap, 'sessions', 'Sessions') || [];
  return stableSessionRows(allSessions.filter((session) => {
    const id = valueOf(session, 'id', 'ID');
    return !id || !state.hiddenSessions.has(id);
  }));
}

function setModalVisible(id, visible) {
  const modal = $(id);
  modal.classList.toggle('hidden', !visible);
  if (visible) modal.classList.remove('modal-maximized');
}

function closeModal(id) {
  if (id === 'login-modal') {
    if (!state.connected) {
      Quit();
      return;
    }
    state.loginDismissed = true;
  }
  setModalVisible(id, false);
}

function minimizeModal(id) {
  if (id === 'login-modal' && !state.connected) {
    state.loginDismissed = false;
    setModalVisible('login-modal', true);
    $('password')?.focus();
    return;
  }
  setModalVisible(id, false);
}

function setLoginVisible(visible) {
  setModalVisible('login-modal', visible);
}

function toggleModalMaximize(id) {
  const modal = $(id);
  resetDialogPosition(modal);
  modal.classList.toggle('modal-maximized');
}

function resetDialogPosition(modal) {
  const dialog = modal?.querySelector('.dialog');
  if (!dialog) return;
  dialog.style.position = '';
  dialog.style.left = '';
  dialog.style.top = '';
  dialog.style.margin = '';
}

function enableDraggableDialogs() {
  document.querySelectorAll('.modal-backdrop .dialog-header').forEach((header) => {
    header.addEventListener('pointerdown', (event) => {
      if (event.button !== 0) return;
      if (event.target.closest('button, input, select, textarea, summary, details')) return;
      const modal = header.closest('.modal-backdrop');
      const dialog = header.closest('.dialog');
      if (!modal || !dialog || modal.classList.contains('modal-maximized')) return;

      const rect = dialog.getBoundingClientRect();
      const offsetX = event.clientX - rect.left;
      const offsetY = event.clientY - rect.top;
      dialog.style.position = 'fixed';
      dialog.style.left = `${rect.left}px`;
      dialog.style.top = `${rect.top}px`;
      dialog.style.margin = '0';
      dialog.classList.add('dragging');
      header.setPointerCapture?.(event.pointerId);

      const move = (moveEvent) => {
        const maxLeft = Math.max(8, window.innerWidth - dialog.offsetWidth - 8);
        const maxTop = Math.max(8, window.innerHeight - dialog.offsetHeight - 8);
        const left = Math.min(Math.max(8, moveEvent.clientX - offsetX), maxLeft);
        const top = Math.min(Math.max(8, moveEvent.clientY - offsetY), maxTop);
        dialog.style.left = `${left}px`;
        dialog.style.top = `${top}px`;
      };
      const up = () => {
        dialog.classList.remove('dragging');
        window.removeEventListener('pointermove', move);
        window.removeEventListener('pointerup', up);
      };
      window.addEventListener('pointermove', move);
      window.addEventListener('pointerup', up, { once: true });
    });
  });
}

function enableWorkspaceSplitter() {
  const splitter = $('splitter');
  const shell = document.querySelector('.shell');
  if (!splitter || !shell) return;
  const applyBottomHeight = (height) => {
    const shellRect = shell.getBoundingClientRect();
    const minBottom = 180;
    const fixedTop = 64 + 40 + 5 + 24;
    const minWorkspace = 140;
    const maxBottom = Math.max(minBottom, Math.round(shellRect.height - fixedTop - minWorkspace));
    const bottomHeight = Math.min(Math.max(minBottom, Math.round(height)), maxBottom);
    shell.style.gridTemplateRows = `64px 40px minmax(0, 1fr) 5px ${bottomHeight}px 24px`;
    return bottomHeight;
  };
  const savedHeight = Number(localStorage.getItem('rangoon.bottomHeight') || '');
  if (Number.isFinite(savedHeight) && savedHeight > 0) {
    applyBottomHeight(savedHeight);
  }
  splitter.addEventListener('pointerdown', (event) => {
    if (event.button !== 0) return;
    event.preventDefault();
    splitter.setPointerCapture?.(event.pointerId);
    document.body.classList.add('resizing');
    const move = (moveEvent) => {
      const shellRect = shell.getBoundingClientRect();
      const height = shellRect.bottom - moveEvent.clientY;
      const bottomHeight = applyBottomHeight(height);
      localStorage.setItem('rangoon.bottomHeight', String(bottomHeight));
    };
    const up = () => {
      document.body.classList.remove('resizing');
      splitter.releasePointerCapture?.(event.pointerId);
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up, { once: true });
  });
}

function enableColumnResize(tableSelector) {
  const table = document.querySelector(tableSelector);
  if (!table) return;
  table.querySelectorAll('th').forEach((th) => {
    if (th.querySelector('.col-resizer')) return;
    const grip = document.createElement('span');
    grip.className = 'col-resizer';
    grip.title = 'Drag to resize column';
    th.appendChild(grip);
    grip.addEventListener('pointerdown', (event) => {
      event.preventDefault();
      event.stopPropagation();
      document.body.classList.add('col-resizing');
      grip.setPointerCapture?.(event.pointerId);

      const startX = event.clientX;
      const startWidth = th.offsetWidth;
      const move = (moveEvent) => {
        const nextWidth = Math.max(64, startWidth + moveEvent.clientX - startX);
        th.style.width = `${nextWidth}px`;
        th.style.minWidth = `${nextWidth}px`;
      };
      const up = () => {
        document.body.classList.remove('col-resizing');
        window.removeEventListener('pointermove', move);
        window.removeEventListener('pointerup', up);
      };
      window.addEventListener('pointermove', move);
      window.addEventListener('pointerup', up, { once: true });
    });
  });
}

function appendEvent(line) {
  const now = new Date().toLocaleTimeString();
  state.events.push(`[${now}] ${line}`);
  if (state.events.length > 500) state.events.shift();
  if (state.activeBottomTab === 'event-log') renderEventLog();
}

function setListenerPanelStatus(message = '') {
  const el = $('listener-panel-status');
  if (el) el.textContent = message;
}

function showListenerActionError(message) {
  appendEvent(message);
  setListenerPanelStatus(message);
  window.alert(message);
}

function renderEventLog() {
  const el = $('event-log');
  el.textContent = state.events.join('\n') + (state.events.length ? '\n' : '');
  el.scrollTop = el.scrollHeight;
}

function appendConsole(sessionID, line, type = 'output', persist = true, operator = state.operatorName) {
	if (type === 'command') rememberCommand(`session:${sessionID}`, extractCommandFromTerminalLine(line));
	if (!state.consoles.has(sessionID)) state.consoles.set(sessionID, []);
	const entry = { line, type, at: new Date().toISOString(), operator };
  state.consoles.get(sessionID).push(entry);
  ensureSessionTab(sessionID);
  if (state.activeBottomTab === `session:${sessionID}`) {
    renderSessionConsole(sessionID);
  }
  if (persist) persistTerminalLine(sessionID, entry);
}

function ensureSessionTab(sessionID) {
  const tabID = `session:${sessionID}`;
  if ([...document.querySelectorAll('#bottom-tabs button')].some((b) => b.dataset.tab === tabID)) return;
  $('bottom-tabs').appendChild(createClosableTab(tabID, `Beacon ${shortID(sessionID)}`));
}

function ensureFeatureTab(tabID, label) {
  if ([...document.querySelectorAll('#bottom-tabs button')].some((b) => b.dataset.tab === tabID)) return;
  $('bottom-tabs').appendChild(createClosableTab(tabID, label));
}

function ensureProxyTerminalTab() {
  ensureFeatureTab('proxy-terminal', 'Proxy Terminal');
}

function createClosableTab(tabID, label) {
  const button = document.createElement('button');
  button.dataset.tab = tabID;
  button.innerHTML = `<span>${escapeHTML(label)}</span><span class="tab-close" title="Close tab">×</span>`;
  button.addEventListener('click', (event) => {
    if (event.target.closest('.tab-close')) {
      closeBottomTab(tabID);
      return;
    }
    activateTab(tabID);
  });
  return button;
}

function closeBottomTab(tabID) {
  const button = [...document.querySelectorAll('#bottom-tabs button')].find((item) => item.dataset.tab === tabID);
  button?.remove();
  if (state.activeBottomTab === tabID) {
    activateTab('event-log');
  }
}

function activateTab(tabID) {
  const sessionID = tabID.startsWith('session:') ? tabID.slice('session:'.length) : state.selectedSession;
  switchCommandContext(commandContextFor(tabID, sessionID));
  state.activeBottomTab = tabID;
  document.querySelectorAll('#bottom-tabs button').forEach((button) => {
    button.classList.toggle('active', button.dataset.tab === tabID);
  });
  updateCommandPrompt();
  $('event-log').classList.toggle('hidden', tabID === 'listeners' || tabID === 'wasm-modules' || tabID === 'playbooks' || tabID === 'downloads' || tabID === 'proxies' || tabID === 'jobs');
  $('listener-panel').classList.toggle('hidden', tabID !== 'listeners');
  $('wasm-panel').classList.toggle('hidden', tabID !== 'wasm-modules');
  $('playbook-panel').classList.toggle('hidden', tabID !== 'playbooks');
  $('downloads-panel').classList.toggle('hidden', tabID !== 'downloads');
  $('proxies-panel').classList.toggle('hidden', tabID !== 'proxies');
  $('jobs-panel').classList.toggle('hidden', tabID !== 'jobs');
  if (tabID === 'event-log') {
    renderEventLog();
    return;
  }
  if (tabID === 'proxy-terminal') {
    renderProxyTerminal();
    return;
  }
  if (tabID === 'listeners') {
    renderListenerPanel();
    return;
  }
  if (tabID === 'wasm-modules') {
    renderWASMPanel();
    return;
  }
  if (tabID === 'playbooks') {
    renderPlaybookPanel();
    return;
  }
  if (tabID === 'downloads') {
    loadDownloads();
    return;
  }
  if (tabID === 'proxies') {
    loadProxies();
    return;
  }
  if (tabID === 'jobs') {
    loadJobs();
    return;
  }
  if (tabID.startsWith('session:')) {
    const sessionID = tabID.slice('session:'.length);
    selectSessionFromTab(sessionID);
    renderSessionConsole(sessionID);
  }
}

function updateCommandPrompt() {
  const prompt = $('command-prompt');
  if (!prompt) return;
  if (state.activeBottomTab === 'proxy-terminal') {
    prompt.textContent = 'proxy>';
    return;
  }
  prompt.textContent = 'beacon>';
}

function interactSession(sessionID) {
  if (!sessionID) {
    appendEvent('interact failed: no selected session ID');
    return;
  }
  state.selectedSession = sessionID;
  switchCommandContext(commandContextFor(`session:${sessionID}`, sessionID));
  ensureSessionTab(sessionID);
  updateSelectedSessionPanel();
  renderSnapshot();
  loadSessionTranscript(sessionID);
  activateTab(`session:${sessionID}`);
}

function renderSessionConsole(sessionID) {
  const lines = state.consoles.get(sessionID) || [];
  const el = $('event-log');
  el.innerHTML = lines
    .map((entry) => {
      const item = typeof entry === 'string' ? { line: entry, type: 'output' } : entry;
      return `<span class="terminal-line terminal-${escapeHTML(item.type || 'output')}"><span class="terminal-time">[${escapeHTML(formatConsoleTime(item.at))}]</span> ${terminalOperatorPrefix(item)}${escapeHTML(item.line)}</span>`;
    })
    .join('\n') + (lines.length ? '\n' : '');
  el.scrollTop = el.scrollHeight;
}

function appendProxyConsole(line, type = 'output') {
  if (type === 'command') rememberCommand('proxy-terminal', extractCommandFromTerminalLine(line));
  state.proxyTerminal.push({ line, type, at: new Date().toISOString() });
  if (state.proxyTerminal.length > 500) state.proxyTerminal.shift();
  ensureProxyTerminalTab();
  if (state.activeBottomTab === 'proxy-terminal') {
    renderProxyTerminal();
  }
}

function renderProxyTerminal() {
  const el = $('event-log');
  el.innerHTML = state.proxyTerminal
    .map((entry) => `<span class="terminal-line terminal-${escapeHTML(entry.type || 'output')}"><span class="terminal-time">[${escapeHTML(formatConsoleTime(entry.at))}]</span> ${escapeHTML(entry.line)}</span>`)
    .join('\n') + (state.proxyTerminal.length ? '\n' : '');
  el.scrollTop = el.scrollHeight;
}

function openProxyTerminal() {
  ensureProxyTerminalTab();
  if (!state.proxyTerminal.length) {
    appendProxyConsole('Proxy terminal ready. Configure proxychains manually, then run commands here. Rangoon will execute them with proxychains4.', 'help');
  }
  activateTab('proxy-terminal');
}

function formatConsoleTime(raw) {
  const date = raw ? new Date(raw) : new Date();
  const value = Number.isNaN(date.getTime()) ? new Date() : date;
  const hh = String(value.getHours()).padStart(2, '0');
  const mm = String(value.getMinutes()).padStart(2, '0');
  const ss = String(value.getSeconds()).padStart(2, '0');
  return `${hh}:${mm}:${ss}`;
}

function terminalOperatorPrefix(item) {
  const operator = String(item.operator || '').trim();
  if (!operator || operator === state.operatorName) return '';
  return `<span class="terminal-operator">[${escapeHTML(operator)}]</span> `;
}

async function refresh() {
  try {
    const snap = await Snapshot();
    state.snapshot = snap || {};
    state.connected = Boolean(valueOf(snap, 'connected', 'Connected'));
    renderSnapshot();
    if (state.activeBottomTab === 'downloads') await loadDownloads();
    if (state.activeBottomTab === 'proxies') await loadProxies();
    if (state.activeBottomTab === 'jobs') await loadJobs();
    if (state.activeBottomTab === 'playbooks') renderPlaybookPanel();
  } catch (err) {
    state.connected = false;
    state.snapshot = {};
    state.selectedSession = '';
    switchCommandContext(commandContextFor());
    state.selectedListener = '';
    state.consoles.clear();
    state.restoredConsoles.clear();
    state.loginDismissed = false;
    renderSnapshot();
    setLoginVisible(true);
    $('connection-status').classList.remove('connected');
    $('connection-status').textContent = `Error: ${err}`;
  }
}

function renderSnapshot() {
  const snap = state.snapshot || {};
  const sessions = visibleSessionsFromSnapshot();
  const listeners = currentListeners();
  const clients = valueOf(snap, 'clients', 'Clients') || [];
  const health = valueOf(snap, 'health', 'Health') || {};
  const connected = Boolean(valueOf(snap, 'connected', 'Connected'));
  const apiURL = valueOf(snap, 'api_url', 'APIURL');
  if (apiURL) saveAPIURL(apiURL);

  $('connection-status').classList.toggle('connected', connected);
  $('connection-status').textContent = connected
    ? `Connected: ${apiURL || 'operator API'} | Sessions: ${sessions.length} | Clients: ${clients.length}`
    : 'Disconnected';
  setLoginVisible(!connected && !state.loginDismissed);
  $('session-count').textContent = String(sessions.length);

  const body = document.querySelector('#sessions-table tbody');
  const existingRows = new Map();
  body.querySelectorAll('tr[data-session-id]').forEach((row) => {
    existingRows.set(row.dataset.sessionId, row);
  });
  const seenRows = new Set();
  for (const session of sessions) {
    const id = valueOf(session, 'id', 'ID');
    if (!id) continue;
    let tr = existingRows.get(id);
    if (!tr) {
      tr = document.createElement('tr');
      tr.dataset.sessionId = id;
      tr.addEventListener('click', () => selectSession(id));
      tr.addEventListener('dblclick', () => interactSession(id));
      tr.addEventListener('contextmenu', (event) => {
        event.preventDefault();
        selectSession(id);
        openSessionContextMenu(id, event.clientX, event.clientY);
      });
    }
    renderSessionRow(tr, session, health, listeners);
    body.appendChild(tr);
    seenRows.add(id);
  }
  for (const [id, row] of existingRows) {
    if (!seenRows.has(id)) row.remove();
  }
  updateSessionTimeColumns();

  renderListenerDialogList(listeners);
  renderListenerPanel();
  renderPayloadListenerOptions(listeners);
  if (state.selectedSession) updateSelectedSessionPanel();
}

function renderSessionRow(tr, session, health, listeners) {
  const meta = valueOf(session, 'meta', 'Meta') || {};
  const id = valueOf(session, 'id', 'ID');
  const addrs = sessionAddresses(valueOf(meta, 'addrs', 'Addrs'));
  const exiting = isSessionExitPending(id);
  const live = Boolean(valueOf(session, 'live', 'Live')) && !exiting;
  const color = state.sessionColors[id];

  tr.className = '';
  tr.classList.toggle('selected', id === state.selectedSession);
  tr.classList.toggle('session-live-row', live);
  tr.classList.toggle('session-exiting-row', exiting);
  if (color) tr.classList.add(`row-${color}`);

  const rowHTML = `
      <td class="state-cell">${sessionIcon(session, meta, exiting)}</td>
      <td>${escapeHTML(addrs.external)}</td>
      <td>${escapeHTML(addrs.internal)}</td>
      <td>${escapeHTML(listenerDisplay(session, health, listeners))}</td>
      <td>${escapeHTML(valueOf(meta, 'username', 'Username') || '-')}</td>
      <td>${escapeHTML(valueOf(meta, 'hostname', 'Hostname') || '-')}</td>
      <td>${escapeHTML(valueOf(session, 'note', 'Note') || '')}</td>
      <td>rangoon</td>
      <td>${escapeHTML(valueOf(meta, 'pid', 'PID') || '-')}</td>
      <td>${escapeHTML(valueOf(meta, 'arch', 'Arch') || '-')}</td>
      <td class="last-cell"></td>
      <td class="sleep-cell"></td>
    `;
  if (tr.dataset.rowHtml !== rowHTML) {
    tr.innerHTML = rowHTML;
    tr.dataset.rowHtml = rowHTML;
  }
}

function updateSessionTimeColumns() {
  const sessionsByID = new Map();
  for (const session of visibleSessionsFromSnapshot()) {
    const id = valueOf(session, 'id', 'ID');
    if (id) sessionsByID.set(id, session);
  }
  document.querySelectorAll('#sessions-table tbody tr[data-session-id]').forEach((tr) => {
    const session = sessionsByID.get(tr.dataset.sessionId);
    if (!session) return;
    const meta = valueOf(session, 'meta', 'Meta') || {};
    const lastCell = tr.querySelector('.last-cell');
    const sleepCell = tr.querySelector('.sleep-cell');
    if (lastCell) lastCell.textContent = formatAgo(valueOf(session, 'last_seen', 'LastSeen'));
    if (sleepCell) sleepCell.textContent = formatSleepSetting(meta);
  });
}

function stableSessionRows(sessions) {
  for (const session of sessions) {
    const id = valueOf(session, 'id', 'ID');
    if (id && !state.sessionOrder.has(id)) {
      state.sessionOrder.set(id, state.nextSessionOrder++);
    }
  }
  return [...sessions].sort((a, b) => {
    const liveA = Boolean(valueOf(a, 'live', 'Live'));
    const liveB = Boolean(valueOf(b, 'live', 'Live'));
    if (liveA !== liveB) return liveA ? -1 : 1;
    const orderA = state.sessionOrder.get(valueOf(a, 'id', 'ID')) || 0;
    const orderB = state.sessionOrder.get(valueOf(b, 'id', 'ID')) || 0;
    return orderA - orderB;
  });
}

function sessionIcon(session, meta, exiting = false) {
  const live = Boolean(valueOf(session, 'live', 'Live')) && !exiting;
  const high = isHighPrivilege(meta);
  const stateName = exiting ? 'exiting' : (live ? 'active' : 'dead');
  const title = `${exiting ? 'exit queued' : (live ? 'active' : 'dead')}${high ? ', high privilege' : ''}`;
  return `
    <span class="session-icon session-${stateName}" title="${escapeHTML(title)}" aria-label="${escapeHTML(title)}">
      <span class="monitor-screen"></span>
      ${high ? '<span class="priv-sparkle">✦</span>' : ''}
    </span>
  `;
}

function isSessionExitPending(sessionID) {
  return Boolean(sessionID && state.exitingSessions.has(sessionID));
}

function markSessionExitPending(sessionID) {
  if (!sessionID) return;
  state.exitingSessions.set(sessionID, Date.now());
  renderSnapshot();
}

function isHighPrivilege(meta) {
  const uid = String(valueOf(meta, 'uid', 'UID') || '').trim();
  const user = String(valueOf(meta, 'username', 'Username') || '').toLowerCase();
  return uid === '0' || user === 'root' || user === 'administrator' || user === 'system';
}

function listenerDisplay(session, health, listeners = []) {
	const named = valueOf(session, 'listener_name', 'ListenerName');
	if (named) return named;
	const healthAddr = valueOf(health, 'listener_addr', 'ListenerAddr');
	const matching = listeners.find((listener) => valueOf(listener, 'bind_addr', 'BindAddr') === healthAddr);
	if (matching) return valueOf(matching, 'name', 'Name');
	const active = listeners.filter((listener) => !['stopped', 'failed'].includes(valueOf(listener, 'status', 'Status')));
	if (active.length === 1) return valueOf(active[0], 'name', 'Name');
	return healthAddr ? 'default' : '-';
}

function listenerHostPort(listener) {
  const rawURL = valueOf(listener, 'public_url', 'PublicURL') || '';
  try {
    const parsed = new URL(rawURL);
    return {
      host: parsed.hostname || '-',
      port: parsed.port || defaultPortForScheme(parsed.protocol),
      bindto: valueOf(listener, 'bind_addr', 'BindAddr') || '-'
    };
  } catch {
    const bind = valueOf(listener, 'bind_addr', 'BindAddr') || '-';
    const [host, port] = bind.split(':');
    return { host: host || '-', port: port || '-', bindto: bind };
  }
}

function defaultPortForScheme(protocol) {
  switch (protocol) {
    case 'https:':
    case 'wss:':
    case 'quic:':
    case 'tcp:':
      return '443';
    default:
      return '-';
  }
}

function renderListenerPanel() {
  const body = $('listener-table-body');
  if (!body) return;
  const listeners = currentListeners();
  const names = new Set(listeners.map((listener) => valueOf(listener, 'name', 'Name')).filter(Boolean));
  if (state.selectedListener && !names.has(state.selectedListener)) {
    state.selectedListener = '';
  }
  body.innerHTML = '';
  if (!state.connected) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="7">Not connected. Connect to the operator API to load server-side listeners.</td>';
    body.appendChild(row);
    return;
  }
  for (const listener of listeners) {
    const name = valueOf(listener, 'name', 'Name');
    const row = document.createElement('tr');
    row.dataset.listenerName = name;
    row.classList.toggle('selected', name === state.selectedListener);
    const hp = listenerHostPort(listener);
    row.innerHTML = `
      <td>${escapeHTML(name)}</td>
      <td>${escapeHTML(valueOf(listener, 'type', 'Type'))}</td>
      <td>${escapeHTML(hp.host)}</td>
      <td>${escapeHTML(hp.port)}</td>
      <td>${escapeHTML(hp.bindto)}</td>
      <td>${escapeHTML(valueOf(listener, 'status', 'Status') || '-')}</td>
      <td>${escapeHTML(valueOf(listener, 'public_url', 'PublicURL') || '-')}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedListener = name;
      renderListenerPanel();
    });
    row.addEventListener('dblclick', () => editListener(name));
    body.appendChild(row);
  }
  if (!listeners.length) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="7">No listeners. Click Add to create one.</td>';
    body.appendChild(row);
  }
}

function renderWASMPanel() {
  const body = $('wasm-table-body');
  if (!body) return;
  body.innerHTML = '';
  for (const rowInfo of scriptPanelRows()) {
    const row = document.createElement('tr');
    row.classList.toggle('selected', rowInfo.commandIDs.includes(state.selectedScriptModule));
    row.dataset.wasmId = rowInfo.id;
    row.innerHTML = `
      <td>${escapeHTML(rowInfo.commandLabel)}</td>
      <td>${escapeHTML(rowInfo.typeLabel)}</td>
      <td>${escapeHTML(rowInfo.moduleLabel)}</td>
      <td>${escapeHTML(rowInfo.displayPath)}</td>
      <td>${escapeHTML(rowInfo.status || '-')}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedScriptModule = rowInfo.selectedCommandID;
      renderWASMPanel();
    });
    body.appendChild(row);
  }
  if (!state.scriptModules.length) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="5">No scripts loaded. Click Load to add a script manifest JSON or local module file, then run the loaded command from a Beacon terminal.</td>';
    body.appendChild(row);
  }
}

function renderPlaybookPanel() {
  const body = $('playbook-table-body');
  if (!body) return;
  body.innerHTML = '';
  for (const playbook of state.playbooks) {
    const row = document.createElement('tr');
    row.dataset.playbookId = playbook.id;
    row.classList.toggle('selected', playbook.id === state.selectedPlaybook);
    row.innerHTML = `
      <td>${escapeHTML(playbook.name || '-')}</td>
      <td>${escapeHTML(formatPlaybookStepSummary(playbook))}</td>
      <td>${escapeHTML(formatPlaybookOptions(playbook))}</td>
      <td>${escapeHTML(playbook.lastRun || '-')}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedPlaybook = playbook.id;
      renderPlaybookPanel();
    });
    row.addEventListener('dblclick', () => openPlaybookDialog('edit', playbook.id));
    body.appendChild(row);
  }
  if (!state.playbooks.length) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="4">No playbooks. Click New to create a command list, then Run it against the selected session.</td>';
    body.appendChild(row);
  }
}

function formatPlaybookStepSummary(playbook) {
  const steps = Array.isArray(playbook.steps) ? playbook.steps : [];
  if (!steps.length) return 'no commands';
  const names = steps.slice(0, 4).map((step) => step.command).filter(Boolean);
  const suffix = steps.length > names.length ? `, +${steps.length - names.length} more` : '';
  return `${steps.length}: ${names.join(', ')}${suffix}`;
}

function formatPlaybookOptions(playbook) {
  const parts = [];
  parts.push(playbook.stopOnError === false ? 'continue on error' : 'stop on error');
  const delay = Number(playbook.delaySeconds || 0);
  if (delay > 0) parts.push(`${delay}s delay`);
  return parts.join(', ') || '-';
}

function scriptPanelRows() {
  const rows = new Map();
  for (const mod of state.scriptModules) {
    const hasManifest = Boolean(mod.manifest);
    const key = hasManifest ? `manifest:${mod.manifest}` : `single:${mod.id}`;
    if (!rows.has(key)) {
      rows.set(key, {
        id: key,
        manifest: mod.manifest || '',
        selectedCommandID: mod.id,
        commandIDs: [],
        commandNames: [],
        moduleLabel: mod.module || mod.name || '-',
        displayPath: scriptDisplayPath(mod),
        status: mod.status || '-',
        types: new Set()
      });
    }
    const row = rows.get(key);
    row.commandIDs.push(mod.id);
    row.commandNames.push(mod.command);
    row.types.add(scriptTypeLabel(mod));
    if ((mod.status || '') > (row.status || '')) row.status = mod.status;
  }

  return [...rows.values()].map((row) => {
    const typeList = [...row.types];
    const commandCount = row.commandNames.length;
    return {
      ...row,
      typeLabel: typeList.length === 1 ? typeList[0] : 'mixed',
      commandLabel: commandCount === 1
        ? row.commandNames[0]
        : `${row.moduleLabel} (${commandCount} commands)`
    };
  });
}

function scriptTypeLabel(mod) {
  return mod.payloadType === 'wasm' ? 'wasm' :
         mod.payloadType === 'bof' ? 'bof' :
         mod.payloadType === 'dylib' ? 'dylib' : 'macho';
}

function scriptDisplayPath(mod) {
  return mod?.manifest || mod?.displayPath || mod?.path || '-';
}

function scriptPayloadPath(mod) {
  return mod?.payloadPath || mod?.path || '';
}

async function loadDownloads() {
  try {
    state.downloads = await Downloads();
    renderDownloadsPanel();
  } catch (err) {
    appendEvent(`downloads load failed: ${err}`);
  }
}

function renderDownloadsPanel() {
  const body = $('downloads-table-body');
  if (!body) return;
  body.innerHTML = '';
  const downloads = Array.isArray(state.downloads) ? state.downloads : [];
  for (const rec of downloads) {
    const key = valueOf(rec, 'id', 'ID');
    const sessionID = valueOf(rec, 'session_id', 'SessionID');
    const session = findSession(sessionID);
    const meta = valueOf(session, 'meta', 'Meta') || {};
    const host = valueOf(meta, 'hostname', 'Hostname') || shortID(sessionID) || '-';
    const row = document.createElement('tr');
    row.dataset.downloadKey = key;
    row.classList.toggle('selected', key === state.selectedDownload);
    row.innerHTML = `
      <td>${escapeHTML(host)}</td>
      <td>${escapeHTML(valueOf(rec, 'name', 'Name') || '-')}</td>
      <td>${escapeHTML(valueOf(rec, 'remote_path', 'RemotePath') || '-')}</td>
      <td>${escapeHTML(valueOf(rec, 'operator', 'Operator') || '-')}</td>
      <td>${escapeHTML(formatTransferProgress(rec))}</td>
      <td>${escapeHTML(String(valueOf(rec, 'chunks', 'Chunks') || '-'))}</td>
      <td>${escapeHTML(valueOf(rec, 'status', 'Status') || '-')}</td>
      <td>${escapeHTML(formatConsoleTime(valueOf(rec, 'completed_at', 'CompletedAt') || valueOf(rec, 'requested_at', 'RequestedAt')))}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedDownload = key;
      renderDownloadsPanel();
    });
    body.appendChild(row);
  }
  if (!downloads.length) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="8">No downloads. Use: download &lt;remote-path&gt;, then Sync Files.</td>';
    body.appendChild(row);
  }

}

function selectedDownloadRecord() {
  return (Array.isArray(state.downloads) ? state.downloads : [])
    .find((rec) => valueOf(rec, 'id', 'ID') === state.selectedDownload);
}

async function loadProxies() {
  try {
    state.proxies = await Proxies();
    state.proxyError = '';
    renderProxiesPanel();
  } catch (err) {
    state.proxyError = String(err);
    renderProxiesPanel();
    appendEvent(`proxy pivots load failed: ${err}`);
  }
}

function renderProxiesPanel() {
  const body = $('proxies-table-body');
  if (!body) return;
  body.innerHTML = '';
  const proxies = Array.isArray(state.proxies) ? state.proxies : [];
  for (const proxy of proxies) {
    const id = valueOf(proxy, 'id', 'ID') || 'proxy';
    const sessionID = valueOf(proxy, 'session_id', 'SessionID');
    const session = findSession(sessionID);
    const meta = valueOf(session, 'meta', 'Meta') || {};
    const row = document.createElement('tr');
    row.dataset.proxyId = id;
    row.classList.toggle('selected', id === state.selectedProxy);
    row.innerHTML = `
      <td>${escapeHTML(valueOf(meta, 'username', 'Username') || '-')}</td>
      <td>${escapeHTML(valueOf(meta, 'hostname', 'Hostname') || '-')}</td>
      <td>${escapeHTML(valueOf(meta, 'pid', 'PID') || '-')}</td>
      <td>${escapeHTML(valueOf(proxy, 'type', 'Type') || '-')}</td>
      <td>${escapeHTML(valueOf(proxy, 'bind_addr', 'BindAddr') || '-')}</td>
      <td>${escapeHTML(valueOf(proxy, 'destination', 'Destination') || '-')}</td>
      <td>${escapeHTML(shortID(sessionID) || '-')}</td>
      <td>${escapeHTML(valueOf(proxy, 'status', 'Status') || '-')}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedProxy = id;
      renderProxiesPanel();
    });
    body.appendChild(row);
  }
  if (!proxies.length) {
    const row = document.createElement('tr');
    row.innerHTML = state.proxyError
      ? `<td colspan="8">Proxy pivots unavailable: ${escapeHTML(state.proxyError)}</td>`
      : '<td colspan="8">No proxy pivots. Start from a Beacon terminal with: socks [port]</td>';
    body.appendChild(row);
  }
}

function setOptimisticSocksProxy(sessionID, addr) {
  const session = findSession(sessionID) || {};
  state.proxyError = '';
  state.proxies = [{
    id: 'socks',
    ID: 'socks',
    type: 'socks5',
    Type: 'socks5',
    session_id: sessionID,
    SessionID: sessionID,
    bind_addr: addr,
    BindAddr: addr,
    destination: '',
    Destination: '',
    status: 'running',
    Status: 'running'
  }];
  renderProxiesPanel();
}

async function loadJobs() {
  const sessions = valueOf(state.snapshot || {}, 'sessions', 'Sessions') || [];
  const rows = [];
  for (const session of sessions) {
    const sessionID = valueOf(session, 'id', 'ID');
    if (!sessionID || state.hiddenSessions.has(sessionID)) continue;
    try {
      const tasks = await TaskLog(sessionID);
      for (const task of Array.isArray(tasks) ? tasks : []) {
        rows.push({ session, task });
      }
    } catch (err) {
      appendEvent(`jobs load failed for ${shortID(sessionID)}: ${err}`);
    }
  }
  state.jobs = rows;
  renderJobsPanel();
}

function renderJobsPanel() {
  const body = $('jobs-table-body');
  if (!body) return;
  body.innerHTML = '';
  const rows = Array.isArray(state.jobs) ? state.jobs : [];
  const active = rows.filter(isActionableJob);
  for (const item of active) {
    const session = item.session || {};
    const task = item.task || {};
    const sessionID = valueOf(session, 'id', 'ID') || valueOf(task, 'session_id', 'SessionID');
    const taskID = valueOf(task, 'id', 'ID');
    const meta = valueOf(session, 'meta', 'Meta') || {};
    const key = `${sessionID}:${taskID}`;
    const args = valueOf(task, 'args', 'Args') || [];
    const command = [valueOf(task, 'cmd', 'Cmd'), ...(Array.isArray(args) ? args : [])].filter(Boolean).join(' ');
    const row = document.createElement('tr');
    row.dataset.jobKey = key;
    row.dataset.sessionId = sessionID;
    row.dataset.taskId = taskID;
    row.classList.toggle('selected', key === state.selectedJob);
    row.innerHTML = `
      <td>${escapeHTML(shortID(sessionID) || '-')}</td>
      <td>${escapeHTML(valueOf(meta, 'hostname', 'Hostname') || '-')}</td>
      <td>${escapeHTML(taskID || '-')}</td>
      <td>${escapeHTML(valueOf(task, 'state', 'State') || '-')}</td>
      <td>${escapeHTML(taskAge(task))}</td>
      <td>${escapeHTML(valueOf(task, 'operator', 'Operator') || '-')}</td>
      <td>${escapeHTML(command || '-')}</td>
    `;
    row.addEventListener('click', () => {
      state.selectedJob = key;
      renderJobsPanel();
    });
    body.appendChild(row);
  }
  if (!active.length) {
    const row = document.createElement('tr');
    row.innerHTML = '<td colspan="7">No active jobs for live sessions.</td>';
    body.appendChild(row);
  }
}

function isActionableJob({ session, task }) {
  const stateName = valueOf(task, 'state', 'State');
  if (!['queued', 'sent', 'running'].includes(stateName)) return false;
  const sessionID = valueOf(session, 'id', 'ID') || valueOf(task, 'session_id', 'SessionID');
  if (isSessionExitPending(sessionID)) return false;
  return Boolean(valueOf(session, 'live', 'Live'));
}

function selectedJobRecord() {
  const selected = String(state.selectedJob || '');
  if (!selected) return null;
  return (Array.isArray(state.jobs) ? state.jobs : []).find(({ session, task }) => {
    const sessionID = valueOf(session, 'id', 'ID') || valueOf(task, 'session_id', 'SessionID');
    const taskID = valueOf(task, 'id', 'ID');
    return `${sessionID}:${taskID}` === selected;
  }) || null;
}

function formatBytes(value) {
  const n = Number(value || 0);
  if (!n) return '-';
  if (n < 1024) return `${n}b`;
  if (n < 1024 * 1024) return `${Math.round(n / 1024)}kb`;
  return `${(n / (1024 * 1024)).toFixed(1)}mb`;
}

function formatTransferProgress(rec) {
  const received = Number(valueOf(rec, 'received_size', 'ReceivedSize') || valueOf(rec, 'size', 'Size') || 0);
  const total = Number(valueOf(rec, 'total_size', 'TotalSize') || 0);
  if (total > 0) {
    const pct = Math.min(100, Math.round((received / total) * 100));
    return `${formatBytes(received)} / ${formatBytes(total)} (${pct}%)`;
  }
  return formatBytes(received);
}

async function loadWASMModuleFromPrompt() {
  let path = '';
  try {
    path = await SelectScriptFile();
  } catch (err) {
    appendEvent(`script file picker failed: ${err}`);
    window.alert(`Script file picker failed: ${err}`);
    return;
  }
  if (!path) {
    appendEvent('script load cancelled');
    return;
  }
  const cleanPath = path.trim();
  if (!cleanPath) return;
  try {
    const manifest = await LoadWASMManifest(cleanPath);
    const moduleName = valueOf(manifest, 'name', 'Name') || cleanPath;
    const moduleVersion = valueOf(manifest, 'version', 'Version') || '';
    const manifestPath = valueOf(manifest, 'path', 'Path') || cleanPath;
    const commands = valueOf(manifest, 'commands', 'Commands') || [];
    let loaded = 0;
    for (const command of commands) {
      const commandName = valueOf(command, 'name', 'Name');
      const wasmPath = valueOf(command, 'wasm', 'WASM');
      const bofPath = valueOf(command, 'bof', 'BOF');
      const dylibPath = valueOf(command, 'dylib', 'Dylib');
      const machoPath = valueOf(command, 'macho', 'Macho');

      if (!commandName || (!wasmPath && !bofPath && !dylibPath && !machoPath)) continue;

      const payloadPath = wasmPath || bofPath || dylibPath || machoPath;
      const payloadType = wasmPath ? 'wasm' : bofPath ? 'bof' : dylibPath ? 'dylib' : 'macho';
      const id = `${commandName}:${payloadPath}`;

      const record = {
        id,
        command: commandName,
        module: moduleVersion ? `${moduleName} ${moduleVersion}` : moduleName,
        manifest: manifestPath,
        displayPath: manifestPath,
        payloadPath,
        path: payloadPath,
        payloadType,
        usage: valueOf(command, 'usage', 'Usage') || `${commandName} [args...]`,
        description: valueOf(command, 'description', 'Description') || valueOf(manifest, 'description', 'Description') || 'Script module',
        defaultArgs: valueOf(command, 'args', 'Args') || [],
        args: '',
        status: `loaded ${formatConsoleTime(new Date().toISOString())}`
      };

      const idx = state.scriptModules.findIndex((mod) => mod.id === id || mod.command === commandName);
      if (idx >= 0) {
        record.args = state.scriptModules[idx].args || '';
        state.scriptModules[idx] = record;
      } else {
        state.scriptModules.push(record);
      }
      state.selectedScriptModule = id;
      loaded++;
    }
    saveScriptModules();
    openWASMManager();
    appendEvent(`script loaded: ${loaded} command(s) from ${cleanPath}`);
  } catch (err) {
    appendEvent(`script load failed: ${err}`);
    window.alert(`Script load failed: ${err}`);
  }
}

function selectedScriptModule() {
  return state.scriptModules.find((mod) => mod.id === state.selectedScriptModule);
}

function selectedWASMModule() {
  return selectedScriptModule();
}

function unloadSelectedWASMModule() {
  const mod = selectedScriptModule();
  if (!mod) {
    appendEvent('select a script first');
    return;
  }
  if (mod.manifest) {
    const manifest = mod.manifest;
    const count = state.scriptModules.filter((item) => item.manifest === manifest).length;
    state.scriptModules = state.scriptModules.filter((item) => item.manifest !== manifest);
    state.selectedScriptModule = state.scriptModules[0]?.id || '';
    saveScriptModules();
    renderWASMPanel();
    appendEvent(`script manifest unloaded: ${manifest} (${count} command(s))`);
    return;
  }
  state.scriptModules = state.scriptModules.filter((item) => item.id !== mod.id);
  state.selectedScriptModule = state.scriptModules[0]?.id || '';
  saveScriptModules();
  renderWASMPanel();
  appendEvent(`script command unloaded: ${mod.command}`);
}

async function reloadSelectedWASMModule() {
  const mod = selectedScriptModule();
  if (!mod) {
    appendEvent('select a script first');
    return;
  }
  if (mod.manifest) {
    await loadWASMManifestPath(mod.manifest);
    return;
  }
  mod.status = `reloaded ${formatConsoleTime(new Date().toISOString())}`;
  saveScriptModules();
  renderWASMPanel();
  appendEvent(`script command reloaded: ${mod.command}`);
}

async function loadWASMManifestPath(path) {
  const before = state.scriptModules.length;
  const cleanPath = String(path || '').trim();
  if (!cleanPath) return;
  const manifest = await LoadWASMManifest(cleanPath);
  const moduleName = valueOf(manifest, 'name', 'Name') || cleanPath;
  const moduleVersion = valueOf(manifest, 'version', 'Version') || '';
  const manifestPath = valueOf(manifest, 'path', 'Path') || cleanPath;
  const commands = valueOf(manifest, 'commands', 'Commands') || [];
  for (const command of commands) {
    const commandName = valueOf(command, 'name', 'Name');
    const wasmPath = valueOf(command, 'wasm', 'WASM');
    const bofPath = valueOf(command, 'bof', 'BOF');
    const dylibPath = valueOf(command, 'dylib', 'Dylib');
    const machoPath = valueOf(command, 'macho', 'Macho');

    if (!commandName || (!wasmPath && !bofPath && !dylibPath && !machoPath)) continue;

    const payloadPath = wasmPath || bofPath || dylibPath || machoPath;
    const payloadType = wasmPath ? 'wasm' : bofPath ? 'bof' : dylibPath ? 'dylib' : 'macho';
    const id = `${commandName}:${payloadPath}`;

    const record = {
      id,
      command: commandName,
      module: moduleVersion ? `${moduleName} ${moduleVersion}` : moduleName,
      manifest: manifestPath,
      displayPath: manifestPath,
      payloadPath,
      path: payloadPath,
      payloadType,
      usage: valueOf(command, 'usage', 'Usage') || `${commandName} [args...]`,
      description: valueOf(command, 'description', 'Description') || valueOf(manifest, 'description', 'Description') || 'Script module',
      defaultArgs: valueOf(command, 'args', 'Args') || [],
      args: '',
      status: `reloaded ${formatConsoleTime(new Date().toISOString())}`
    };
    const idx = state.scriptModules.findIndex((mod) => mod.id === id || mod.command === commandName);
    if (idx >= 0) {
      record.args = state.scriptModules[idx].args || '';
      state.scriptModules[idx] = record;
    } else {
      state.scriptModules.push(record);
    }
    state.selectedScriptModule = id;
  }
  saveScriptModules();
  renderWASMPanel();
  appendEvent(`script manifest reloaded: ${state.scriptModules.length - before} new command(s) from ${cleanPath}`);
}

function findWASMCommand(commandName) {
  const needle = String(commandName || '').toLowerCase();
  return state.scriptModules.find((mod) => String(mod.command || '').toLowerCase() === needle);
}

async function runWASMCommand(mod, argLine, alreadyDisplayed = false) {
  if (!mod) return false;
  if (!state.selectedSession) {
    appendEvent('select a session before running a script');
    return { handled: true, error: 'select a session before running a script' };
  }
  const args = [...(Array.isArray(mod.defaultArgs) ? mod.defaultArgs : []), ...splitCommandArgs(argLine || '')];
  mod.args = argLine || '';
  mod.status = `queued ${formatConsoleTime(new Date().toISOString())}`;
  saveScriptModules();
  renderWASMPanel();
  if (!alreadyDisplayed) appendConsole(state.selectedSession, `beacon> ${[mod.command, argLine].filter(Boolean).join(' ')}`, 'command');

  try {
    let res;
    switch (mod.payloadType) {
      case 'wasm':
        res = await QueueWASMModule(state.selectedSession, scriptPayloadPath(mod), args);
        break;
      case 'bof':
        res = await QueueBOFModule(state.selectedSession, scriptPayloadPath(mod), args);
        break;
      case 'dylib':
        res = await QueueDylibModule(state.selectedSession, scriptPayloadPath(mod));
        break;
      case 'macho':
        res = await QueueMachOModule(state.selectedSession, scriptPayloadPath(mod), args);
        break;
      default:
        throw new Error(`unknown payload type: ${mod.payloadType}`);
    }
    const taskID = valueOf(res, 'task_id', 'TaskID');
    appendConsole(state.selectedSession, `[*] queued ${taskID}`, 'status');
    return { handled: true, taskID };
  } catch (err) {
    appendConsole(state.selectedSession, `error: ${err}`, 'error');
    return { handled: true, error: String(err) };
  }
  return { handled: true };
}

function splitCommandArgs(line) {
  const args = [];
  let current = '';
  let quote = '';
  let escaped = false;
  for (const ch of String(line || '')) {
    if (escaped) {
      current += ch;
      escaped = false;
      continue;
    }
    if (ch === '\\') {
      escaped = true;
      continue;
    }
    if (quote) {
      if (ch === quote) quote = '';
      else current += ch;
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      continue;
    }
    if (/\s/.test(ch)) {
      if (current) {
        args.push(current);
        current = '';
      }
      continue;
    }
    current += ch;
  }
  if (current) args.push(current);
  return args;
}

function formatLoadedWASMCommands() {
  if (!state.scriptModules.length) return 'Loaded scripts: none';
  const lines = ['Loaded scripts', '', `${pad('COMMAND', 24)} ${pad('TYPE', 8)} ${pad('MODULE', 24)} DESCRIPTION`];
  for (const mod of state.scriptModules) {
    const typeLabel = mod.payloadType === 'wasm' ? 'wasm' :
                      mod.payloadType === 'bof' ? 'bof' :
                      mod.payloadType === 'dylib' ? 'dylib' : 'macho';
    lines.push(`${pad(mod.command, 24)} ${pad(typeLabel, 8)} ${pad(mod.module || '-', 24)} ${mod.description || '-'}`);
  }
  lines.push('', 'Use: help <command> or type <command> [args...] in a Beacon terminal.');
  return lines.join('\n');
}

function formatWASMCommandHelp(mod) {
  const typeLabel = mod.payloadType === 'wasm' ? 'WASM' :
                    mod.payloadType === 'bof' ? 'BOF / Object' :
                    mod.payloadType === 'dylib' ? 'Dylib' : 'Mach-O Executable';
  return [
    `Script command: ${mod.command}`,
    `usage: ${mod.usage || `${mod.command} [args...]`}`,
    `module: ${mod.module || '-'}`,
    `type: ${typeLabel}`,
    `path: ${scriptDisplayPath(mod)}`,
    mod.manifest ? `payload: ${scriptPayloadPath(mod)}` : '',
    `what: ${mod.description || 'Script module'}`,
    ''
  ].filter((line) => line !== '').join('\n');
}

function selectedScriptManifestCommands(mod) {
  if (!mod?.manifest) return [];
  return state.scriptModules.filter((item) => item.manifest === mod.manifest);
}

function formatScriptManifestHelp(mod) {
  const commands = selectedScriptManifestCommands(mod);
  if (commands.length <= 1) return formatWASMCommandHelp(mod);
  const lines = [
    `Script manifest: ${mod.module || '-'}`,
    `path: ${scriptDisplayPath(mod)}`,
    `commands: ${commands.length}`,
    '',
    `${pad('COMMAND', 28)} ${pad('TYPE', 8)} USAGE`
  ];
  for (const command of commands) {
    lines.push(`${pad(command.command, 28)} ${pad(scriptTypeLabel(command), 8)} ${command.usage || `${command.command} [args...]`}`);
  }
  lines.push('', 'Use: help <command> for one command, or type <command> [args...] in a Beacon terminal.');
  return lines.join('\n');
}

function scriptHelpText() {
  const mod = selectedScriptModule();
  if (mod) return formatScriptManifestHelp(mod);
  return [
    'Script Manager help',
    '',
    'Purpose',
    '  Load script definitions into this operator UI. Loaded script commands are',
    '  executed from a Beacon terminal, not from this manager panel.',
    '',
    'Workflow',
    '  1. Click Load and choose a script manifest JSON or a single module file.',
    '  2. Select or double-click a Beacon session.',
    '  3. Type the script command in the Beacon terminal with its arguments.',
    '',
    'Supported payload types:',
    '  .wasm   - Sandboxed WASI module',
    '  .o      - Native BOF object file',
    '  .dylib  - Dynamic library',
    '  (exec)  - Mach-O executable',
    '',
    'Direct local module commands:',
    '  wasm <local-file.wasm> [args...]',
    '  bof <local-file.o> [args...]',
    '  macho <local-file> [args...]',
    '  dylib <local-file.dylib>',
    '',
    'Remote execution:',
    '  exec <program> [args...] runs an existing program on the Beacon host.',
    '  It does not upload a local file. Use macho/bof/dylib for local files.',
    '',
    'Example',
    '  beacon> hello one two',
    '',
    'Buttons',
    '  Load       Add a local script JSON manifest or single module path.',
    '  Unload     Remove the selected script command from this UI.',
    '  Reload     Re-read the selected command manifest.',
    '  Script Help',
    '             Show help for the selected script command, or list loaded scripts.',
    '',
    formatLoadedWASMCommands()
  ].join('\n');
}

function showScriptHelp() {
  const text = scriptHelpText();
  const mod = selectedScriptModule();
  $('script-help-title').textContent = mod ? `Script Help: ${mod.command}` : 'Script Manager Help';
  $('script-help-content').textContent = text;
  setModalVisible('script-help-modal', true);
  appendEvent('script help displayed');
}

function openListenerManager() {
  ensureFeatureTab('listeners', 'Listeners');
  renderListenerPanel();
  activateTab('listeners');
}

function openWASMManager() {
  ensureFeatureTab('wasm-modules', 'Scripts');
  renderWASMPanel();
  activateTab('wasm-modules');
}

function openPlaybookManager() {
  ensureFeatureTab('playbooks', 'Playbooks');
  renderPlaybookPanel();
  activateTab('playbooks');
}

function openDownloadsManager() {
  ensureFeatureTab('downloads', 'Downloads');
  activateTab('downloads');
  loadDownloads();
}

function openProxiesManager() {
  ensureFeatureTab('proxies', 'Proxy Pivots');
  activateTab('proxies');
  loadProxies();
}

function openJobsManager() {
  ensureFeatureTab('jobs', 'Jobs');
  activateTab('jobs');
  loadJobs();
}

function openSessionContextMenu(sessionID, x, y) {
  state.contextSession = sessionID;
  const menu = $('session-menu');
  menu.classList.remove('hidden');
  const rect = menu.getBoundingClientRect();
  const left = Math.min(x, window.innerWidth - rect.width - 8);
  const top = Math.min(y, window.innerHeight - rect.height - 8);
  menu.style.left = `${Math.max(8, left)}px`;
  menu.style.top = `${Math.max(8, top)}px`;
}

function closeSessionContextMenu() {
  state.contextSession = '';
  $('session-menu').classList.add('hidden');
}

function openTerminalContextMenu(x, y) {
  const menu = $('terminal-menu');
  menu.classList.remove('hidden');
  const rect = menu.getBoundingClientRect();
  const left = Math.min(x, window.innerWidth - rect.width - 8);
  const top = Math.min(y, window.innerHeight - rect.height - 8);
  menu.style.left = `${Math.max(8, left)}px`;
  menu.style.top = `${Math.max(8, top)}px`;
}

function closeTerminalContextMenu() {
  $('terminal-menu').classList.add('hidden');
}

function openCommandInputContextMenu(x, y) {
  const menu = $('command-input-menu');
  menu.classList.remove('hidden');
  const rect = menu.getBoundingClientRect();
  const left = Math.min(x, window.innerWidth - rect.width - 8);
  const top = Math.min(y, window.innerHeight - rect.height - 8);
  menu.style.left = `${Math.max(8, left)}px`;
  menu.style.top = `${Math.max(8, top)}px`;
}

function closeCommandInputContextMenu() {
  $('command-input-menu').classList.add('hidden');
}

function renderListenerDialogList(listeners) {
  const root = $('listener-existing');
  if (!root) return;
  root.innerHTML = '';
  if (!listeners.length) {
    root.innerHTML = '<div class="empty-row">No listeners yet.</div>';
    return;
  }
  for (const listener of listeners) {
    const name = valueOf(listener, 'name', 'Name');
    const row = document.createElement('div');
    row.className = 'existing-row';
    row.innerHTML = `
      <div>
        <strong>${escapeHTML(name)}</strong>
        <span>${escapeHTML(valueOf(listener, 'type', 'Type'))}</span>
        <small>${escapeHTML(valueOf(listener, 'bind_addr', 'BindAddr'))} → ${escapeHTML(valueOf(listener, 'public_url', 'PublicURL'))}</small>
      </div>
      <div class="row-actions">
        <button type="button" data-listener-edit="${escapeHTML(name)}">Edit</button>
        <button type="button" data-listener-stop="${escapeHTML(name)}">Stop</button>
        <button type="button" class="danger" data-listener-delete="${escapeHTML(name)}">Delete</button>
      </div>
    `;
    root.appendChild(row);
  }
  root.querySelectorAll('button[data-listener-edit]').forEach((button) => {
    button.addEventListener('click', () => editListener(button.dataset.listenerEdit));
  });
	  root.querySelectorAll('button[data-listener-stop]').forEach((button) => {
    button.addEventListener('click', async () => {
      const name = button.dataset.listenerStop;
      try {
        setListenerPanelStatus(`stopping listener ${name}...`);
        await StopListener(name);
	        removeListenerFromSnapshot(name);
	        appendEvent(`listener stopped: ${name}`);
	        setListenerPanelStatus(`listener stopped: ${name}`);
	        await refresh();
      } catch (err) {
        const message = `listener stop failed: ${err}`;
        showListenerActionError(message);
      }
	    });
	  });
	  root.querySelectorAll('button[data-listener-delete]').forEach((button) => {
    button.addEventListener('click', async () => {
      const name = button.dataset.listenerDelete;
      try {
        setListenerPanelStatus(`deleting listener ${name}...`);
        await StopListener(name);
	        removeListenerFromSnapshot(name);
	        if (state.editingListener === name) {
	          state.editingListener = '';
	          resetListenerForm();
	        }
	        appendEvent(`listener deleted: ${name}`);
	        setListenerPanelStatus(`listener deleted: ${name}`);
	        await refresh();
      } catch (err) {
        const message = `listener delete failed: ${err}`;
        showListenerActionError(message);
      }
	    });
	  });
}

function renderPayloadListenerOptions(listeners, preferredValue = undefined) {
  const payloadListener = $('payload-listener');
  const previousValue = preferredValue !== undefined ? preferredValue : payloadListener.value;
  payloadListener.innerHTML = '<option value="">manual/default</option>';
  for (const listener of listeners) {
    const option = document.createElement('option');
    option.value = valueOf(listener, 'name', 'Name');
    option.textContent = `${valueOf(listener, 'name', 'Name')} (${valueOf(listener, 'type', 'Type')})`;
    payloadListener.appendChild(option);
  }
  const values = new Set(Array.from(payloadListener.options).map((option) => option.value));
  if (values.has(previousValue)) {
    payloadListener.value = previousValue;
  } else {
    payloadListener.value = '';
  }
}

function openListenerDialog(mode = 'add') {
  if (mode === 'add') {
    state.editingListener = '';
    $('listener-dialog-title').textContent = 'Add Listener';
    $('listener-submit').textContent = 'Add Listener';
    $('listener-edit-note').classList.add('hidden');
    $('listener-status').textContent = '';
  }
  setModalVisible('listener-modal', true);
  $('listener-name').focus();
}

function resetListenerForm() {
  $('listener-name').value = 'lab-https';
  $('listener-type').value = 'https-beacon';
  $('listener-bind').value = ':8443';
  $('listener-url').value = 'https://127.0.0.1:8443';
  openListenerDialog('add');
}

function editListener(name) {
  const listener = currentListeners().find((item) => valueOf(item, 'name', 'Name') === name);
  if (!listener) return;
  state.editingListener = name;
  $('listener-dialog-title').textContent = `Edit Listener: ${name}`;
  $('listener-submit').textContent = 'Save Listener';
  $('listener-edit-note').classList.remove('hidden');
  $('listener-status').textContent = '';
  $('listener-name').value = valueOf(listener, 'name', 'Name');
  $('listener-type').value = valueOf(listener, 'type', 'Type');
  $('listener-bind').value = valueOf(listener, 'bind_addr', 'BindAddr');
  $('listener-url').value = valueOf(listener, 'public_url', 'PublicURL');
  setModalVisible('listener-modal', true);
}

function currentListeners() {
  return valueOf(state.snapshot, 'listeners', 'Listeners') || [];
}

function selectedListenerName() {
  const listeners = currentListeners();
  if (state.selectedListener && listeners.some((listener) => valueOf(listener, 'name', 'Name') === state.selectedListener)) {
    return state.selectedListener;
  }
  const selectedRow = document.querySelector('#listener-table-body tr.selected[data-listener-name]');
  const rowName = selectedRow?.dataset?.listenerName || '';
  if (rowName && listeners.some((listener) => valueOf(listener, 'name', 'Name') === rowName)) {
    state.selectedListener = rowName;
    return rowName;
  }
  return '';
}

function removeListenerFromSnapshot(name) {
  const snap = state.snapshot || {};
  const listeners = valueOf(snap, 'listeners', 'Listeners') || [];
  const filtered = listeners.filter((listener) => valueOf(listener, 'name', 'Name') !== name);
  if ('listeners' in snap || !('Listeners' in snap)) {
    snap.listeners = filtered;
  }
  if ('Listeners' in snap) {
    snap.Listeners = filtered;
  }
  if (state.selectedListener === name) state.selectedListener = '';
  renderSnapshot();
}

function openPayloadDialog() {
  const listeners = currentListeners();
  const selectedListener = state.selectedListener && listeners.some((listener) => valueOf(listener, 'name', 'Name') === state.selectedListener)
    ? state.selectedListener
    : undefined;
  renderPayloadListenerOptions(listeners, selectedListener);
  $('generate-output').textContent = '';
  setModalVisible('payload-modal', true);
  $('payload-listener').focus();
}

function selectSession(sessionID) {
  state.selectedSession = sessionID;
  switchCommandContext(commandContextFor());
  updateSelectedSessionPanel();
  renderSnapshot();
}

function selectSessionFromTab(sessionID) {
  if (!sessionID || state.selectedSession === sessionID) return;
  state.selectedSession = sessionID;
  switchCommandContext(commandContextFor());
  updateSelectedSessionPanel();
  renderSnapshot();
  loadSessionTranscript(sessionID);
}

function selectedSessionObject() {
  const sessions = valueOf(state.snapshot, 'sessions', 'Sessions') || [];
  return sessions.find((session) => valueOf(session, 'id', 'ID') === state.selectedSession);
}

function updateSelectedSessionPanel() {
  const session = selectedSessionObject();
  if (!session) {
    $('selected-session').textContent = 'none';
    $('session-bar').textContent = 'no session selected';
    return;
  }
  const meta = valueOf(session, 'meta', 'Meta') || {};
  const id = valueOf(session, 'id', 'ID');
  const host = valueOf(meta, 'hostname', 'Hostname') || '-';
  const user = valueOf(meta, 'username', 'Username') || '-';
  const os = valueOf(meta, 'os', 'OS') || '-';
  const arch = valueOf(meta, 'arch', 'Arch') || '-';
  const pid = valueOf(meta, 'pid', 'PID') || '-';
  const note = valueOf(session, 'note', 'Note') || '';
  const tags = valueOf(session, 'tags', 'Tags') || [];
  $('selected-session').textContent = `${host} | ${user} | ${os}/${arch} | ${shortID(id)}`;
  $('session-note').value = note;
  $('session-tags').value = Array.isArray(tags) ? tags.join(', ') : '';
  $('session-bar').textContent = `[${host}] - ${arch} | ${user} | ${os} | pid ${pid} | ${shortID(id)} | Note: ${note || '-'}`;
}

function openSelectedSessionModal() {
  if (!state.selectedSession) {
    appendEvent('select a session first');
    return;
  }
  updateSelectedSessionPanel();
  setModalVisible('session-modal', true);
}

async function loadSessionTranscript(sessionID, force = false) {
  if (!sessionID) return;
  if (!force && state.restoredConsoles.has(sessionID)) return;
  try {
    let lines = terminalEventsToLines(await TerminalLog(sessionID));
    if (!lines.length || !lines.some((entry) => entry.type !== 'command')) {
      const [tasks, results] = await Promise.all([TaskLog(sessionID), Results(sessionID)]);
      lines = buildSessionTranscript(tasks, results);
    }
    mergeCommandHistoryFromConsoleLines(`session:${sessionID}`, lines);
    const existing = state.consoles.get(sessionID) || [];
    state.consoles.set(sessionID, existing.length ? [...lines, ...existing] : lines);
    state.restoredConsoles.add(sessionID);
    if (state.activeBottomTab === `session:${sessionID}`) {
      renderSessionConsole(sessionID);
    }
  } catch (err) {
    appendConsole(sessionID, `history load failed: ${err}`, 'error', false);
  }
}

async function connect() {
  try {
    $('login-status').textContent = 'Connecting...';
    const apiURL = $('api-url').value.trim();
    const snap = await Connect({
      url: apiURL,
      ca_file: $('ca-file').value,
      password: $('password').value,
      token_file: $('token-file').value,
      client_name: $('client-name').value
    });
    state.snapshot = snap || {};
    state.connected = true;
    saveAPIURL(apiURL);
    state.operatorName = $('client-name').value.trim();
    state.consoles.clear();
    state.restoredConsoles.clear();
    state.loginDismissed = false;
    setLoginVisible(false);
    $('login-status').textContent = '';
    appendEvent('connected to operator API');
    renderSnapshot();
    appendEvent(`listeners loaded: ${currentListeners().length}`);
  } catch (err) {
    state.connected = false;
    state.snapshot = {};
    state.selectedSession = '';
    switchCommandContext(commandContextFor());
    state.selectedListener = '';
    state.consoles.clear();
    state.restoredConsoles.clear();
    state.loginDismissed = false;
    renderSnapshot();
    setLoginVisible(true);
    $('login-status').textContent = `Connect failed: ${err}`;
    appendEvent(`connect failed: ${err}`);
  }
}

async function saveListener() {
  const name = $('listener-name').value.trim();
  const type = $('listener-type').value.trim();
  const bind = $('listener-bind').value.trim();
  const url = $('listener-url').value.trim();
  if (!name || !bind || !url) {
    $('listener-status').textContent = 'name, bind, and public URL are required';
    return;
  }

  try {
    appendEvent(`listener save requested: ${name} ${type} ${bind} -> ${url}`);
    if (state.editingListener) {
      const oldName = state.editingListener;
      const oldListener = currentListeners().find((item) => valueOf(item, 'name', 'Name') === oldName);
      const unchanged = oldListener &&
        name === valueOf(oldListener, 'name', 'Name') &&
        type === valueOf(oldListener, 'type', 'Type') &&
        bind === valueOf(oldListener, 'bind_addr', 'BindAddr') &&
        url === valueOf(oldListener, 'public_url', 'PublicURL');
      if (unchanged) {
        $('listener-status').textContent = '';
        state.editingListener = '';
        setModalVisible('listener-modal', false);
        appendEvent(`listener unchanged: ${name}`);
        setListenerPanelStatus(`listener unchanged: ${name}`);
        await refresh();
        return;
      }
      $('listener-status').textContent = `saving listener ${oldName}...`;
      setListenerPanelStatus(`updating listener ${oldName}...`);
      await UpdateListener(oldName, name, type, bind, url);
      const editMessage = oldName === name
        ? `listener edited: ${name}`
        : `listener renamed: ${oldName} -> ${name}`;
      appendEvent(editMessage);
      setListenerPanelStatus(editMessage);
      state.selectedListener = name;
    } else {
      $('listener-status').textContent = `adding listener ${name}...`;
      setListenerPanelStatus(`adding listener ${name}...`);
      await AddListener(name, type, bind, url);
      appendEvent(`listener added: ${name}`);
      setListenerPanelStatus(`listener added: ${name}`);
      state.selectedListener = name;
    }
    $('listener-status').textContent = '';
    state.editingListener = '';
    await refresh();
    setModalVisible('listener-modal', false);
    appendEvent(`listeners loaded: ${currentListeners().length}`);
  } catch (err) {
    const message = `listener save failed: ${err}`;
    $('listener-status').textContent = message;
    showListenerActionError(message);
  }
}

async function generatePayload() {
  $('generate-output').textContent = 'building...';
  try {
    const res = await GeneratePayload({
      listener_name: $('payload-listener').value,
      goos: $('payload-os').value,
      goarch: $('payload-arch').value,
      sleep: $('payload-sleep').value,
      jitter: $('payload-jitter').value,
      out_dir: $('payload-out').value,
      output_name: $('payload-name').value
    });
    const warnings = valueOf(res, 'warnings', 'Warnings') || [];
    $('generate-output').textContent = [
      `built: ${valueOf(res, 'path', 'Path')}`,
      `target: ${valueOf(res, 'goos', 'GOOS')}/${valueOf(res, 'goarch', 'GOARCH')}`,
      `url: ${valueOf(res, 'url', 'URL')}`,
      ...warnings.map((w) => `warning: ${w}`)
    ].join('\n');
  } catch (err) {
    $('generate-output').textContent = `generate failed: ${err}`;
  }
}

async function saveSessionMeta() {
  if (!state.selectedSession) {
    $('session-status').textContent = 'select a session first';
    return;
  }
  try {
    await SetSessionNote(state.selectedSession, $('session-note').value);
    await SetSessionTags(state.selectedSession, $('session-tags').value);
    $('session-status').textContent = '';
    appendEvent(`session metadata saved: ${shortID(state.selectedSession)}`);
    setModalVisible('session-modal', false);
    await refresh();
  } catch (err) {
    $('session-status').textContent = `metadata save failed: ${err}`;
  }
}

async function runCommand(line) {
  const sessionID = state.selectedSession;
  if (!sessionID) {
    appendEvent('select a session first');
    return;
  }
  appendConsole(sessionID, `beacon> ${line}`, 'command');
  if (await runOperatorCommand(sessionID, line)) {
    return;
  }
  const parsed = parseCommandLine(line);
  const wasmMod = findWASMCommand(parsed.cmd);
  if (wasmMod) {
    await runWASMCommand(wasmMod, parsed.rest, true);
    return;
  }
  try {
    const res = await QueueCommand(sessionID, line);
    if (valueOf(res, 'local', 'Local')) {
      const extra = shouldAppendLoadedWASMHelp(line) ? `\n\n${formatLoadedWASMCommands()}` : '';
      appendConsole(sessionID, `${valueOf(res, 'output', 'Output')}${extra}`, 'help');
    } else {
      const taskID = valueOf(res, 'task_id', 'TaskID');
      appendConsole(sessionID, `[*] queued ${taskID}`, 'status');
      rememberQueuedTaskCommand(sessionID, taskID, parsed);
      if (isExitCommand(parsed.cmd)) {
        markSessionExitPending(sessionID);
        appendEvent(`exit queued for ${shortID(sessionID)}`);
      }
    }
  } catch (err) {
    appendConsole(sessionID, `error: ${err}`, 'error');
  }
}

async function runProxyTerminalCommand(line) {
  appendProxyConsole(`proxy> ${line}`, 'command');
  const parsed = parseCommandLine(line);
  if (parsed.cmd === 'help') {
    appendProxyConsole(proxyTerminalHelp(), 'help');
    return;
  }
  if (parsed.cmd === 'clear') {
    state.proxyTerminal = [];
    renderProxyTerminal();
    return;
  }
  if (parsed.cmd === 'socks') {
    if ((parsed.parts[1] || '').toLowerCase() === 'stop') {
      const stopped = await StopSocks();
      appendProxyConsole(stopped ? 'socks listener stopped' : 'socks listener not running', 'status');
      if (stopped) {
        state.proxies = [];
        state.selectedProxy = '';
        state.proxyError = '';
      }
      await loadProxies();
      return;
    }
    await startSocksForSelectedSession(parsed.parts[1] || '1080', appendProxyConsole);
    return;
  }

  try {
    const res = await RunProxyCommand(line);
    const output = valueOf(res, 'output', 'Output') || '';
    const exitCode = Number(valueOf(res, 'exit_code', 'ExitCode') || 0);
    const runner = valueOf(res, 'runner', 'Runner') || 'proxychains';
    const proxy = valueOf(res, 'proxy', 'Proxy') || 'user config';
    if (output) appendProxyConsole(output, exitCode === 0 ? 'output' : 'error');
    if (valueOf(res, 'timed_out', 'TimedOut')) {
      appendProxyConsole(`command timed out after 15m via ${runner} ${proxy}`, 'error');
      return;
    }
    appendProxyConsole(`exit ${exitCode} via ${runner} ${proxy}`, exitCode === 0 ? 'status' : 'error');
  } catch (err) {
    appendProxyConsole(`proxy command failed: ${err}`, 'error');
  }
}

async function startSocksForSelectedSession(rawPort = '1080', writeLine = appendEvent, requestedSessionID = state.selectedSession) {
  const sessionID = requestedSessionID;
  if (!sessionID) {
    writeLine('select a session first', 'error');
    return false;
  }
  const port = Number(rawPort || 1080);
  if (!Number.isInteger(port) || port <= 0 || port > 65535) {
    writeLine('usage: socks [port]', 'error');
    return false;
  }
  try {
    const addr = await StartSocks(sessionID, port);
    writeLine(`socks5 listening on ${addr} via ${shortID(sessionID)}`, 'status');
    setOptimisticSocksProxy(sessionID, addr);
    await loadProxies();
    return true;
  } catch (err) {
    writeLine(`socks failed: ${err}`, 'error');
    return false;
  }
}

function proxyTerminalHelp() {
  return [
    'Proxy Terminal',
    '',
    'Commands run locally through proxychains4/proxychains.',
    'Rangoon does not edit or generate proxychains config.',
    'Edit your proxychains config manually, for example:',
    '  socks5 127.0.0.1 1080',
    '',
    'Built-ins:',
    '  socks [port]   start SOCKS through selected Beacon',
    '  socks stop     stop SOCKS listener',
    '  clear          clear this terminal',
    '',
    'Examples:',
    '  curl https://ifconfig.me',
    '  curl http://target.internal'
  ].join('\n');
}

async function queuePlaybookCommand(sessionID, line) {
  appendConsole(sessionID, `beacon> ${line}`, 'command');
  if (await runOperatorCommand(sessionID, line)) {
    return { local: true };
  }

  const parsed = parseCommandLine(line);
  const wasmMod = findWASMCommand(parsed.cmd);
  if (wasmMod) {
    const previousSession = state.selectedSession;
    state.selectedSession = sessionID;
    try {
      const result = await runWASMCommand(wasmMod, parsed.rest, true);
      return result || { local: true };
    } finally {
      state.selectedSession = previousSession;
    }
  }

  try {
    const res = await QueueCommand(sessionID, line);
    if (valueOf(res, 'local', 'Local')) {
      const extra = shouldAppendLoadedWASMHelp(line) ? `\n\n${formatLoadedWASMCommands()}` : '';
      appendConsole(sessionID, `${valueOf(res, 'output', 'Output')}${extra}`, 'help');
      return { local: true };
    }
    const taskID = valueOf(res, 'task_id', 'TaskID');
    appendConsole(sessionID, `[*] queued ${taskID}`, 'status');
    rememberQueuedTaskCommand(sessionID, taskID, parsed);
    if (isExitCommand(parsed.cmd)) {
      markSessionExitPending(sessionID);
      appendEvent(`exit queued for ${shortID(sessionID)}`);
    }
    return { taskID };
  } catch (err) {
    appendConsole(sessionID, `error: ${err}`, 'error');
    return { error: String(err) };
  }
}

async function runSelectedPlaybook() {
  const playbook = selectedPlaybook();
  if (!playbook) {
    setPlaybookPanelStatus('select a playbook first');
    appendEvent('select a playbook first');
    return;
  }
  if (!state.selectedSession) {
    setPlaybookPanelStatus('select a session first');
    appendEvent('select a session before running a playbook');
    return;
  }
  const steps = normalizedPlaybookSteps(playbook);
  if (!steps.length) {
    setPlaybookPanelStatus('playbook has no commands');
    return;
  }
  if (state.activePlaybookRun && !state.activePlaybookRun.done) {
    setPlaybookPanelStatus(`playbook already running: ${state.activePlaybookRun.playbook.name}`);
    return;
  }

  const run = {
    id: makeID('playbook-run'),
    playbook,
    sessionID: state.selectedSession,
    steps,
    index: 0,
    success: 0,
    error: 0,
    taskID: '',
    done: false
  };
  state.activePlaybookRun = run;
  playbook.lastRun = `running ${formatConsoleTime(new Date().toISOString())}`;
  savePlaybooks();
  renderPlaybookPanel();
  interactSession(run.sessionID);
  appendConsole(run.sessionID, `[*] playbook started: ${playbook.name} (${steps.length} command(s))`, 'status');
  setPlaybookPanelStatus(`running: ${playbook.name}`);
  await runNextPlaybookStep(run);
}

async function runNextPlaybookStep(run) {
  if (!run || run.done || state.activePlaybookRun !== run) return;
  if (run.index >= run.steps.length) {
    finishPlaybookRun(run);
    return;
  }

  const step = run.steps[run.index];
  const line = playbookStepLine(step);
  appendConsole(run.sessionID, `[*] playbook ${run.playbook.name}: [${run.index + 1}/${run.steps.length}] ${line}`, 'status');
  const result = await queuePlaybookCommand(run.sessionID, line);
  if (result?.taskID) {
    run.taskID = result.taskID;
    return;
  }
  if (result?.error) {
    run.error++;
    appendConsole(run.sessionID, `[-] playbook ${run.playbook.name}: [${run.index + 1}/${run.steps.length}] queue error: ${result.error}`, 'error');
    if (run.playbook.stopOnError !== false) {
      finishPlaybookRun(run);
      return;
    }
  } else {
    run.success++;
    appendConsole(run.sessionID, `[+] playbook ${run.playbook.name}: [${run.index + 1}/${run.steps.length}] local command completed`, 'status');
  }
  run.index++;
  scheduleNextPlaybookStep(run);
}

function handlePlaybookTaskResult(sessionID, taskID, error) {
  const run = state.activePlaybookRun;
  if (!run || run.done || run.sessionID !== sessionID || run.taskID !== taskID) return;
  const stepNumber = run.index + 1;
  const line = playbookStepLine(run.steps[run.index]);
  if (error) {
    run.error++;
    appendConsole(run.sessionID, `[-] playbook ${run.playbook.name}: [${stepNumber}/${run.steps.length}] failed: ${line}`, 'error');
    run.taskID = '';
    run.index++;
    if (run.playbook.stopOnError !== false) {
      finishPlaybookRun(run);
      return;
    }
  } else {
    run.success++;
    appendConsole(run.sessionID, `[+] playbook ${run.playbook.name}: [${stepNumber}/${run.steps.length}] completed: ${line}`, 'status');
    run.taskID = '';
    run.index++;
  }
  scheduleNextPlaybookStep(run);
}

function scheduleNextPlaybookStep(run) {
  const delay = Math.max(0, Number(run.playbook.delaySeconds || 0) || 0);
  if (delay > 0 && run.index < run.steps.length) {
    setPlaybookPanelStatus(`waiting ${delay}s before next command`);
    setTimeout(() => runNextPlaybookStep(run), delay * 1000);
    return;
  }
  runNextPlaybookStep(run);
}

function finishPlaybookRun(run) {
  if (!run || run.done) return;
  run.done = true;
  const stopped = run.index < run.steps.length;
  const summary = `[*] playbook ${stopped ? 'stopped' : 'finished'}: ${run.playbook.name} | success: ${run.success} | error: ${run.error}`;
  appendConsole(run.sessionID, summary, run.error ? 'error' : 'status');
  setPlaybookPanelStatus(summary.replace('[*] ', ''));
  run.playbook.lastRun = `${run.error ? 'errors' : 'ok'} ${formatConsoleTime(new Date().toISOString())}`;
  savePlaybooks();
  renderPlaybookPanel();
}

function isExitCommand(cmd) {
  return ['exit', 'quit', 'kill', 'die'].includes(String(cmd || '').toLowerCase());
}

function rememberQueuedTaskCommand(sessionID, taskID, parsed) {
  if (!sessionID || !taskID || !parsed) return;
  state.pendingTaskCommands.set(taskID, {
    sessionID,
    cmd: parsed.cmd,
    parts: parsed.parts || [],
    at: Date.now()
  });
}

function updateCWDFromResult(sessionID, taskID, data, error) {
  if (!sessionID || !taskID || error) return;
  const pending = state.pendingTaskCommands.get(taskID);
  if (!pending || pending.sessionID !== sessionID) return;
  if (pending.cmd !== 'pwd' && pending.cmd !== 'cd') return;
  const cwd = String(data || '').trim().split('\n').filter(Boolean).pop() || '';
  if (cwd.startsWith('/')) {
    state.sessionCWD.set(sessionID, cwd);
  }
  state.pendingTaskCommands.delete(taskID);
}

async function persistTerminalLine(sessionID, entry) {
  try {
    await LogTerminalCommand(sessionID, entry.line, entry.type || 'output');
  } catch (err) {
    appendEvent(`terminal transcript save failed: ${err}`);
  }
}

async function runOperatorCommand(sessionID, line) {
  const parsed = parseCommandLine(line);
  const parts = parsed.parts;
  const cmd = parsed.cmd;
  if (cmd === 'wasmhelp' || cmd === 'wasm-modules' || cmd === 'wasm_modules') {
    appendConsole(sessionID, formatLoadedWASMCommands(), 'help');
    return true;
  }
  if (cmd === 'help' && parts[1]) {
    const mod = findWASMCommand(parts[1]);
    if (mod) {
      appendConsole(sessionID, formatWASMCommandHelp(mod), 'help');
      return true;
    }
  }
  if (cmd === 'download') {
    const args = parseDownloadArgs(parsed);
    if (!args.remote) {
      appendConsole(sessionID, 'usage: download <remote-path>', 'error');
      return true;
    }
    try {
      const rec = await QueueDownload(sessionID, args.remote, args.local);
      const taskID = valueOf(rec, 'task_id', 'TaskID');
      appendConsole(sessionID, `[*] download queued ${taskID}: ${args.remote}`, 'status');
      await loadDownloads();
    } catch (err) {
      appendConsole(sessionID, `download failed: ${err}`, 'error');
    }
    return true;
  }
  if (cmd === 'upload') {
    const args = parseUploadArgs(parsed);
    if (!args.local) {
      appendConsole(sessionID, 'usage: upload <local-path> [remote-path]', 'error');
      return true;
    }
    const remotePath = args.remote || defaultUploadRemotePath(sessionID, args.local);
    try {
      const rec = await QueueUpload(sessionID, args.local, remotePath);
      const taskID = valueOf(rec, 'task_id', 'TaskID');
      appendConsole(sessionID, `[*] upload queued ${taskID}: ${args.local} -> ${remotePath}`, 'status');
      await loadDownloads();
    } catch (err) {
      appendConsole(sessionID, `upload failed: ${err}`, 'error');
    }
    return true;
  }
  if (cmd === 'socks') {
    if ((parts[1] || '').toLowerCase() === 'stop') {
      const stopped = await StopSocks();
      appendConsole(sessionID, stopped ? 'socks listener stopped' : 'socks listener not running', 'status');
      if (stopped) {
        state.proxies = [];
        state.selectedProxy = '';
        state.proxyError = '';
        renderProxiesPanel();
      }
      await loadProxies();
      return true;
    }
    await startSocksForSelectedSession(parts[1] || '1080', (message, type = 'status') => appendConsole(sessionID, message, type), sessionID);
    return true;
  }
  if (cmd === 'tasks') {
    try {
      const tasks = await TaskLog(sessionID);
      appendConsole(sessionID, formatTasks(tasks, false), 'output');
    } catch (err) {
      appendConsole(sessionID, `tasks failed: ${err}`, 'error');
    }
    return true;
  }
  if (cmd === 'jobs') {
    try {
      const tasks = await TaskLog(sessionID);
      appendConsole(sessionID, formatTasks(tasks, true), 'output');
    } catch (err) {
      appendConsole(sessionID, `jobs failed: ${err}`, 'error');
    }
    return true;
  }
  if (cmd === 'jobkill') {
    const taskID = parts[1] || '';
    if (!taskID) {
      appendConsole(sessionID, 'usage: jobkill <task-id>', 'error');
      return true;
    }
    try {
      await CancelTask(sessionID, taskID);
      appendConsole(sessionID, `cancelled ${taskID}`, 'status');
      if (state.activeBottomTab === 'jobs') await loadJobs();
    } catch (err) {
      appendConsole(sessionID, `jobkill failed: ${err}`, 'error');
    }
    return true;
  }
  return false;
}

function parseDownloadArgs(parsed) {
  const parts = parsed.parts || [];
  if (parts.length < 2) return { remote: '', local: '' };
  if (parts.length === 2) return { remote: parts[1], local: '' };
  if (parts.length === 3) return { remote: parts[1], local: parts[2] };
  return { remote: parsed.rest, local: '' };
}

function parseUploadArgs(parsed) {
  const parts = parsed.parts || [];
  if (parts.length < 2) return { local: '', remote: '' };
  if (parts.length === 2) return { local: parts[1], remote: '' };
  return { local: parts[1], remote: parts.slice(2).join(' ') };
}

function defaultUploadRemotePath(sessionID, localPath) {
  const base = String(localPath || '').split(/[\\/]/).filter(Boolean).pop() || 'upload.bin';
  const cwd = String(state.sessionCWD.get(sessionID) || '').trim();
  if (!cwd || cwd === '.') return base;
  if (cwd.endsWith('/')) return `${cwd}${base}`;
  return `${cwd}/${base}`;
}

function parseCommandLine(line) {
  const parts = splitCommandArgs(line);
  const cmd = (parts[0] || '').toLowerCase();
  const rest = String(line || '').trim().slice(parts[0] ? parts[0].length : 0).trim();
  return { parts, cmd, rest };
}

function shouldAppendLoadedWASMHelp(line) {
  const parsed = parseCommandLine(line);
  if (parsed.cmd === 'modules') return true;
  if (parsed.cmd !== 'help') return false;
  return parsed.parts.length === 1 || ['modules', 'wasm', 'wasi'].includes((parsed.parts[1] || '').toLowerCase());
}

function terminalEventsToLines(events) {
  return (Array.isArray(events) ? events : [])
    .map((event) => ({
      line: valueOf(event, 'line', 'Line'),
      type: valueOf(event, 'line_type', 'LineType') || 'output',
      at: valueOf(event, 'at', 'At') || new Date().toISOString(),
      operator: valueOf(event, 'operator', 'Operator') || ''
    }))
    .filter((entry) => entry.line)
    .sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime());
}

function buildSessionTranscript(tasks, results) {
  const events = [];
  for (const task of Array.isArray(tasks) ? tasks : []) {
    const taskID = valueOf(task, 'id', 'ID');
    const queuedAt = valueOf(task, 'queued_at', 'QueuedAt');
    const sentAt = valueOf(task, 'sent_at', 'SentAt');
    const doneAt = valueOf(task, 'done_at', 'DoneAt');
    const commandLine = formatTaskCommandLine(task);
    const operator = valueOf(task, 'operator', 'Operator') || '';
    if (queuedAt) {
      events.push({
        at: queuedAt,
        order: 0,
        type: 'command',
        line: `beacon> ${commandLine}`,
        operator
      });
      events.push({
        at: queuedAt,
        order: 1,
        type: 'status',
        line: `[*] queued ${taskID}`,
        operator
      });
    }
    const stateName = valueOf(task, 'state', 'State');
    if (sentAt && stateName !== 'queued') {
      events.push({
        at: sentAt,
        order: 2,
        type: 'status',
        line: `[*] sent ${taskID}`,
        operator
      });
    }
    if (doneAt && !resultForTask(results, taskID)) {
      events.push({
        at: doneAt,
        order: 4,
        type: 'status',
        line: `[*] ${taskID} ${stateName}`,
        operator
      });
    }
  }
  for (const result of Array.isArray(results) ? results : []) {
    const taskID = valueOf(result, 'task_id', 'TaskID');
    const data = valueOf(result, 'data', 'Data');
    const error = valueOf(result, 'error', 'Error');
    const operator = valueOf(result, 'operator', 'Operator') || '';
    events.push({
      at: valueOf(result, 'at', 'At') || new Date().toISOString(),
      order: 3,
      type: error ? 'error' : 'output',
      line: `[*] [${taskID}] ${error ? `error: ${error}` : data}`,
      operator
    });
  }
  events.sort((a, b) => {
    const atA = new Date(a.at).getTime();
    const atB = new Date(b.at).getTime();
    if (atA !== atB) return atA - atB;
    return a.order - b.order;
  });
  return events.map((ev) => ({ line: ev.line, type: ev.type, at: ev.at, operator: ev.operator || '' }));
}

function resultForTask(results, taskID) {
  return (Array.isArray(results) ? results : []).some((result) => valueOf(result, 'task_id', 'TaskID') === taskID);
}

function formatTaskCommandLine(task) {
  const cmd = valueOf(task, 'cmd', 'Cmd') || '';
  const args = valueOf(task, 'args', 'Args') || [];
  if (cmd === 'wasm' || cmd === 'macho' || cmd === 'bof' || cmd === 'dylib' || cmd === 'object') {
    const moduleArgs = Array.isArray(args) ? args.slice(1) : [];
    return [cmd, '<module-bytes-redacted>', ...moduleArgs].filter(Boolean).join(' ');
  }
  return [cmd, ...(Array.isArray(args) ? args : [])].filter(Boolean).join(' ');
}

function formatTasks(tasks, activeOnly) {
  const rows = (Array.isArray(tasks) ? tasks : []).filter((task) => {
    if (!activeOnly) return true;
    return ['queued', 'sent', 'running'].includes(valueOf(task, 'state', 'State'));
  });
  if (!rows.length) return activeOnly ? 'no queued or running jobs' : 'no tasks';
  const header = `${pad('ID', 8)} ${pad('STATE', 10)} ${pad('AGE', 10)} CMD`;
  const lines = rows.map((task) => {
    const id = valueOf(task, 'id', 'ID');
    const state = valueOf(task, 'state', 'State');
    const age = taskAge(task);
    const args = valueOf(task, 'args', 'Args') || [];
    const cmd = [valueOf(task, 'cmd', 'Cmd'), ...(Array.isArray(args) ? args : [])].filter(Boolean).join(' ');
    return `${pad(id, 8)} ${pad(state, 10)} ${pad(age, 10)} ${cmd}`;
  });
  return [header, ...lines].join('\n');
}

function taskAge(task) {
  const doneAt = valueOf(task, 'done_at', 'DoneAt');
  const sentAt = valueOf(task, 'sent_at', 'SentAt');
  const queuedAt = valueOf(task, 'queued_at', 'QueuedAt');
  const startRaw = sentAt || queuedAt;
  const endRaw = doneAt || new Date().toISOString();
  const start = startRaw ? new Date(startRaw) : null;
  const end = endRaw ? new Date(endRaw) : null;
  if (!start || !end || Number.isNaN(start.getTime()) || Number.isNaN(end.getTime())) return '-';
  const seconds = Math.max(0, Math.round((end.getTime() - start.getTime()) / 1000));
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
  return `${Math.round(seconds / 3600)}h`;
}

function pad(value, width) {
  const text = String(value || '-');
  if (text.length >= width) return text;
  return text + ' '.repeat(width - text.length);
}

async function exitSession(sessionID) {
  if (!sessionID) return;
  const session = findSession(sessionID);
  const live = Boolean(valueOf(session, 'live', 'Live'));
  if (!live) {
    appendEvent(`exit warning: ${shortID(sessionID)} is not active; queued task may never be fetched`);
  }
  appendConsole(sessionID, 'beacon> kill', 'command');
  try {
    const res = await QueueCommand(sessionID, 'kill');
    appendConsole(sessionID, `[*] queued ${valueOf(res, 'task_id', 'TaskID')}`, 'status');
    markSessionExitPending(sessionID);
    appendEvent(`exit queued for ${shortID(sessionID)}`);
  } catch (err) {
    appendConsole(sessionID, `error: ${err}`, 'error');
  }
}

async function removeSession(sessionID) {
  if (!sessionID) {
    appendEvent('remove failed: no selected session ID');
    window.alert('select a session first');
    return;
  }
  appendEvent(`remove requested: ${shortID(sessionID)} (${sessionID})`);
  const session = findSession(sessionID);
  const live = Boolean(valueOf(session, 'live', 'Live'));
  if (live) {
    appendEvent(`remove warning: ${shortID(sessionID)} is active; it can reappear if the agent checks in again`);
  }
  hideSessionLocally(sessionID);
  try {
    appendEvent(`remove API call: ${shortID(sessionID)}`);
    await RemoveSession(sessionID);
  } catch (err) {
    const errorMessage = `session hidden locally, but server remove failed: ${err}`;
    appendEvent(errorMessage);
    window.alert(errorMessage);
    return;
  }
  appendEvent(`session removed: ${shortID(sessionID)}`);
  await refresh();
}

function hideSessionLocally(sessionID) {
  state.hiddenSessions.add(sessionID);
  removeSessionFromSnapshot(sessionID);
  let removedRows = 0;
  document.querySelectorAll('#sessions-table tbody tr').forEach((row) => {
    if (row.dataset.sessionId === sessionID) {
      row.remove();
      removedRows++;
    }
  });
  appendEvent(`local row removal: ${removedRows} row(s) for ${shortID(sessionID)}`);
  $('session-count').textContent = String(document.querySelectorAll('#sessions-table tbody tr').length);
  const tab = [...document.querySelectorAll('#bottom-tabs button')].find((button) => button.dataset.tab === `session:${sessionID}`);
  tab?.remove();
  if (state.selectedSession === sessionID) {
    state.selectedSession = '';
    switchCommandContext(commandContextFor());
    $('session-bar').textContent = 'no session selected';
  }
  if (state.activeBottomTab === `session:${sessionID}`) {
    activateTab('event-log');
  }
  renderSnapshot();
}

function removeSessionFromSnapshot(sessionID) {
  const removeExact = (sessions) => {
    if (!Array.isArray(sessions)) return sessions;
    return sessions.filter((session) => valueOf(session, 'id', 'ID') !== sessionID);
  };
  if (Array.isArray(state.snapshot.sessions)) {
    state.snapshot.sessions = removeExact(state.snapshot.sessions);
  }
  if (Array.isArray(state.snapshot.Sessions)) {
    state.snapshot.Sessions = removeExact(state.snapshot.Sessions);
  }
}

function findSession(sessionID) {
  const sessions = valueOf(state.snapshot, 'sessions', 'Sessions') || [];
  return sessions.find((session) => valueOf(session, 'id', 'ID') === sessionID) || {};
}

function setSessionColor(sessionID, color) {
  if (!sessionID) return;
  if (color === 'none') {
    delete state.sessionColors[sessionID];
  } else {
    state.sessionColors[sessionID] = color;
  }
  saveSessionColors();
  appendEvent(`session color ${color}: ${shortID(sessionID)}`);
  renderSnapshot();
}

function loadSessionColors() {
  try {
    return JSON.parse(localStorage.getItem('rangoon.sessionColors') || '{}');
  } catch {
    return {};
  }
}

function saveSessionColors() {
  localStorage.setItem('rangoon.sessionColors', JSON.stringify(state.sessionColors));
}

function makeID(prefix) {
  if (globalThis.crypto?.randomUUID) return `${prefix}-${globalThis.crypto.randomUUID()}`;
  return `${prefix}-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function selectedPlaybook() {
  return state.playbooks.find((playbook) => playbook.id === state.selectedPlaybook) || null;
}

function normalizedPlaybookSteps(playbook) {
  return (Array.isArray(playbook?.steps) ? playbook.steps : [])
    .map((step) => ({
      command: String(step.command || '').trim(),
      args: String(step.args || '').trim()
    }))
    .filter((step) => step.command);
}

function playbookStepLine(step) {
  return [String(step.command || '').trim(), String(step.args || '').trim()].filter(Boolean).join(' ');
}

function setPlaybookPanelStatus(message = '') {
  const el = $('playbook-panel-status');
  if (el) el.textContent = message;
}

function loadScriptModules() {
  try {
    const modules = JSON.parse(localStorage.getItem('rangoon.scriptModules') || localStorage.getItem('rangoon.wasmModules') || '[]');
    if (!Array.isArray(modules)) return [];
    return modules.map((mod) => ({
      ...mod,
      payloadType: mod.payloadType === 'object' ? 'bof' : mod.payloadType
    }));
  } catch {
    return [];
  }
}

function saveScriptModules() {
  localStorage.setItem('rangoon.scriptModules', JSON.stringify(state.scriptModules));
}

function loadPlaybooks() {
  try {
    const playbooks = JSON.parse(localStorage.getItem('rangoon.playbooks') || '[]');
    if (!Array.isArray(playbooks)) return [];
    return playbooks
      .map((playbook) => ({
        id: String(playbook.id || makeID('playbook')),
        name: String(playbook.name || '').trim(),
        stopOnError: playbook.stopOnError !== false,
        delaySeconds: Math.max(0, Number(playbook.delaySeconds || 0) || 0),
        steps: Array.isArray(playbook.steps) ? playbook.steps
          .map((step) => ({
            command: String(step.command || '').trim(),
            args: String(step.args || '').trim()
          }))
          .filter((step) => step.command) : [],
        lastRun: String(playbook.lastRun || '')
      }))
      .filter((playbook) => playbook.name);
  } catch {
    return [];
  }
}

function savePlaybooks() {
  localStorage.setItem('rangoon.playbooks', JSON.stringify(state.playbooks));
}

function loadWASMModules() {
  return loadScriptModules();
}

function saveWASMModules() {
  saveScriptModules();
}

function commandContextFor(tabID = state.activeBottomTab, sessionID = state.selectedSession) {
  if (tabID === 'proxy-terminal') return 'proxy-terminal';
  return sessionID ? `session:${sessionID}` : '';
}

function commandHistoryKey(context) {
  return `rangoon.commandHistory.${context}`;
}

function loadCommandHistory(context) {
  try {
    const history = JSON.parse(localStorage.getItem(commandHistoryKey(context)) || '[]');
    return Array.isArray(history) ? history.filter((line) => typeof line === 'string' && line.trim()).slice(-200) : [];
  } catch {
    return [];
  }
}

function commandHistoryFor(context) {
  if (!context) return [];
  if (!state.commandHistories.has(context)) {
    state.commandHistories.set(context, loadCommandHistory(context));
  }
  return state.commandHistories.get(context);
}

function saveCommandHistory(context) {
  localStorage.setItem(commandHistoryKey(context), JSON.stringify(commandHistoryFor(context).slice(-200)));
}

function rememberCommand(context, line) {
  const clean = String(line || '').trim();
  if (!context || !clean) return;
  const history = commandHistoryFor(context);
  if (history[history.length - 1] !== clean) {
    history.push(clean);
    if (history.length > 200) {
      history.splice(0, history.length - 200);
    }
    saveCommandHistory(context);
  }
  if (state.commandContext === context) resetCommandHistoryCursor();
}

function extractCommandFromTerminalLine(line) {
  const clean = String(line || '').trim();
  if (!clean) return '';
  return clean.replace(/^(beacon|proxy)>\s*/i, '').trim();
}

function mergeCommandHistoryFromConsoleLines(context, lines) {
  const history = commandHistoryFor(context);
  let changed = false;
  for (const entry of Array.isArray(lines) ? lines : []) {
    const item = typeof entry === 'string' ? { line: entry } : entry;
    if ((item.type || '') !== 'command') continue;
    const clean = extractCommandFromTerminalLine(item.line);
    if (!clean) continue;
    if (!history.includes(clean)) {
      history.push(clean);
      changed = true;
    }
  }
  if (history.length > 200) {
    history.splice(0, history.length - 200);
    changed = true;
  }
  if (changed) saveCommandHistory(context);
}

function resetCommandHistoryCursor() {
  state.commandHistoryIndex = -1;
  state.commandDraft = '';
}

function switchCommandContext(context) {
  if (state.commandContext === context) return;
  const input = $('command-input');
  if (state.commandContext) {
    state.commandDrafts.set(state.commandContext,
      state.commandHistoryIndex === -1 ? input.value : state.commandDraft);
  }
  state.commandContext = context;
  resetCommandHistoryCursor();
  input.value = state.commandDrafts.get(context) || '';
}

function commandHistoryDirection(event) {
  if (event.key === 'ArrowUp' || event.key === 'Up' || event.code === 'ArrowUp' || event.keyCode === 38 || event.which === 38) {
    return -1;
  }
  if (event.key === 'ArrowDown' || event.key === 'Down' || event.code === 'ArrowDown' || event.keyCode === 40 || event.which === 40) {
    return 1;
  }
  return 0;
}

function navigateCommandHistory(direction) {
  const input = $('command-input');
  const history = commandHistoryFor(state.commandContext);
  if (!history.length) return;

  if (state.commandHistoryIndex === -1) {
    state.commandDraft = input.value;
  }

  if (direction < 0) {
    if (state.commandHistoryIndex === -1) {
      state.commandHistoryIndex = history.length - 1;
    } else if (state.commandHistoryIndex > 0) {
      state.commandHistoryIndex -= 1;
    }
  } else if (state.commandHistoryIndex !== -1) {
    if (state.commandHistoryIndex < history.length - 1) {
      state.commandHistoryIndex += 1;
    } else {
      state.commandHistoryIndex = -1;
    }
  }

  input.value = state.commandHistoryIndex === -1 ? state.commandDraft : history[state.commandHistoryIndex];
  const pos = input.value.length;
  input.setSelectionRange(pos, pos);
}

const builtinCommandCompletions = Object.freeze([
  'askpass',
  'bof',
  'browser_history',
  'cat',
  'cd',
  'clipboard',
  'clipboard_watch',
  'creds',
  'defenses',
  'disk_usage',
  'download',
  'dylib',
  'env',
  'exec',
  'exit',
  'find',
  'get',
  'help',
  'hostsweep',
  'info',
  'interfaces',
  'jobs',
  'jobkill',
  'jxa',
  'keychain',
  'keychain_find',
  'kill',
  'link_tcp',
  'ls',
  'macho',
  'mkdir',
  'modules',
  'netstat',
  'osa',
  'persist_list',
  'persist_shellrc',
  'portscan',
  'privesc',
  'ps',
  'ps_net',
  'pwd',
  'read',
  'rm',
  'rportfwd',
  'rinject',
  'rspawn',
  'rspawnto',
  'routes',
  'screenshot',
  'service_status',
  'shell',
  'sleep',
  'socks',
  'spotlight',
  'sshexec',
  'sysinfo',
  'tasks',
  'tcc',
  'upload',
  'wasm',
  'wasm-modules',
  'wasmhelp',
  'whoami',
  'wifi',
  'write'
]);

const helpTargetCompletions = Object.freeze([
  'agent',
  'both',
  'creds',
  'exec',
  'files',
  'generate',
  'linux',
  'listeners',
  'macho',
  'macos',
  'modules',
  'native',
  'network',
  'operator',
  'sessions',
  'system',
  'tasks',
  'wasm'
]);

function uniqueSorted(values) {
  return [...new Set(values.filter(Boolean).map((v) => String(v)))].sort((a, b) => a.localeCompare(b));
}

function commandCompletionValues() {
  return uniqueSorted([
    ...builtinCommandCompletions,
    ...state.scriptModules.map((mod) => mod.command)
  ]);
}

function helpCompletionValues() {
  return uniqueSorted([
    ...helpTargetCompletions,
    ...builtinCommandCompletions,
    ...state.scriptModules.map((mod) => mod.command)
  ]);
}

function commandCatalogValues() {
  return uniqueSorted([
    ...builtinCommandCompletions,
    ...state.scriptModules.map((mod) => mod.command)
  ]);
}

function commandCatalogLabel(command) {
  const mod = findWASMCommand(command);
  return mod ? `${command} (${scriptTypeLabel(mod)})` : command;
}

function normalizeCatalogCommand(value) {
  const raw = String(value || '').trim();
  if (!raw) return '';
  const match = commandCatalogValues().find((command) => command.toLowerCase() === raw.toLowerCase());
  return match || raw;
}

function filteredCommandCatalog(query) {
  const needle = String(query || '').trim().toLowerCase();
  const values = commandCatalogValues();
  if (!needle) return values;
  return values
    .filter((command) => command.toLowerCase().includes(needle) || commandCatalogLabel(command).toLowerCase().includes(needle))
    .slice(0, 40);
}

function commonPrefix(values) {
  if (!values.length) return '';
  let prefix = values[0];
  for (const value of values.slice(1)) {
    let i = 0;
    while (i < prefix.length && i < value.length && prefix[i].toLowerCase() === value[i].toLowerCase()) i++;
    prefix = prefix.slice(0, i);
    if (!prefix) break;
  }
  return prefix;
}

function currentCompletionContext(input) {
  const value = input.value || '';
  const cursor = input.selectionStart ?? value.length;
  const selectionEnd = input.selectionEnd ?? cursor;
  const before = value.slice(0, cursor);

  let match = before.match(/^(\s*)(\S*)$/);
  if (match) {
    return {
      prefix: match[2],
      start: match[1].length,
      end: Math.max(selectionEnd, cursor),
      candidates: commandCompletionValues()
    };
  }

  match = before.match(/^(\s*help\s+)(\S*)$/i);
  if (match) {
    return {
      prefix: match[2],
      start: match[1].length,
      end: Math.max(selectionEnd, cursor),
      candidates: helpCompletionValues()
    };
  }

  return null;
}

function formatCompletionMatches(matches) {
  const width = Math.max(16, Math.min(32, matches.reduce((max, item) => Math.max(max, item.length), 0) + 2));
  const cols = Math.max(1, Math.floor(72 / width));
  const lines = ['matches:'];
  for (let i = 0; i < matches.length; i += cols) {
    lines.push(matches.slice(i, i + cols).map((item) => pad(item, width)).join('').trimEnd());
  }
  return lines.join('\n');
}

function showCompletionMatches(matches) {
  const visible = matches.slice(0, 80);
  const text = matches.length > visible.length
    ? `${formatCompletionMatches(visible)}\n... ${matches.length - visible.length} more`
    : formatCompletionMatches(visible);
  if (state.selectedSession) {
    appendConsole(state.selectedSession, text, 'help', false);
  } else {
    appendEvent(text);
  }
}

function completeCommandInput() {
  const input = $('command-input');
  const ctx = currentCompletionContext(input);
  if (!ctx) return;

  const prefixLower = ctx.prefix.toLowerCase();
  const matches = ctx.candidates.filter((candidate) => candidate.toLowerCase().startsWith(prefixLower));
  if (!matches.length) return;

  let replacement = '';
  if (matches.length === 1) {
    replacement = matches[0];
    const after = input.value.slice(ctx.end);
    if (!after.startsWith(' ')) replacement += ' ';
  } else {
    replacement = commonPrefix(matches);
    showCompletionMatches(matches);
  }

  if (!replacement || replacement.length <= ctx.prefix.length) return;
  input.value = input.value.slice(0, ctx.start) + replacement + input.value.slice(ctx.end);
  const pos = ctx.start + replacement.length;
  input.setSelectionRange(pos, pos);
}

function showRemovedSessions() {
  state.hiddenSessions.clear();
  localStorage.removeItem('rangoon.hiddenSessions');
  appendEvent('removed session rows shown again');
  renderSnapshot();
}

async function copyText(text) {
  const value = String(text || '');
  if (!value) {
    appendEvent('copy skipped: no text');
    return;
  }
  try {
    await navigator.clipboard.writeText(value);
    appendEvent(`copied ${value.length} character(s)`);
    return;
  } catch {
    const area = document.createElement('textarea');
    area.value = value;
    area.setAttribute('readonly', '');
    area.style.position = 'fixed';
    area.style.left = '-9999px';
    document.body.appendChild(area);
    area.select();
    const ok = document.execCommand('copy');
    area.remove();
    appendEvent(ok ? `copied ${value.length} character(s)` : 'copy failed');
  }
}

function commandInputSelection() {
  const input = $('command-input');
  const start = input.selectionStart ?? 0;
  const end = input.selectionEnd ?? start;
  return {
    input,
    start,
    end,
    text: input.value.slice(Math.min(start, end), Math.max(start, end))
  };
}

async function copyCommandInputSelection() {
  const { text } = commandInputSelection();
  await copyText(text);
}

async function cutCommandInputSelection() {
  const { input, start, end, text } = commandInputSelection();
  if (!text) return;
  await copyText(text);
  const left = input.value.slice(0, Math.min(start, end));
  const right = input.value.slice(Math.max(start, end));
  input.value = left + right;
  input.setSelectionRange(left.length, left.length);
  input.focus();
}

async function pasteIntoCommandInput() {
  const input = $('command-input');
  let text = '';
  try {
    text = await navigator.clipboard.readText();
  } catch {
    appendEvent('paste failed: clipboard read is unavailable');
    input.focus();
    return;
  }
  insertIntoCommandInput(text);
}

function insertIntoCommandInput(text) {
  const input = $('command-input');
  const start = input.selectionStart ?? input.value.length;
  const end = input.selectionEnd ?? start;
  const left = input.value.slice(0, Math.min(start, end));
  const right = input.value.slice(Math.max(start, end));
  input.value = left + text + right;
  const pos = left.length + text.length;
  input.setSelectionRange(pos, pos);
  input.focus();
}

function selectAllCommandInput() {
  const input = $('command-input');
  input.focus();
  input.select();
}

function selectedTerminalText() {
  const selection = window.getSelection();
  const text = selection ? selection.toString() : '';
  return text.trimEnd();
}

function activeTabOutput() {
  if (state.activeBottomTab === 'event-log') {
    return state.events.join('\n');
  }
  if (state.activeBottomTab.startsWith('session:')) {
    const sessionID = state.activeBottomTab.slice('session:'.length);
    const lines = state.consoles.get(sessionID) || [];
    return lines.map((entry) => {
      const item = typeof entry === 'string' ? { line: entry } : entry;
      return `[${formatConsoleTime(item.at)}] ${item.line}`;
    }).join('\n');
  }
  if (state.activeBottomTab === 'proxy-terminal') {
    return state.proxyTerminal
      .map((entry) => `[${formatConsoleTime(entry.at)}] ${entry.line}`)
      .join('\n');
  }
  if (state.activeBottomTab === 'wasm-modules') {
    return scriptPanelRows().map((row) => `${row.commandLabel}\t${row.typeLabel}\t${row.moduleLabel}\t${row.displayPath}\t${row.status || '-'}`).join('\n');
  }
  if (state.activeBottomTab === 'playbooks') {
    return state.playbooks
      .map((playbook) => [
        playbook.name || '-',
        formatPlaybookStepSummary(playbook),
        formatPlaybookOptions(playbook),
        playbook.lastRun || '-'
      ].join('\t'))
      .join('\n');
  }
  if (state.activeBottomTab === 'downloads') {
    return (Array.isArray(state.downloads) ? state.downloads : [])
      .map((rec) => [
        valueOf(rec, 'name', 'Name') || '-',
        valueOf(rec, 'remote_path', 'RemotePath') || '-',
        valueOf(rec, 'operator', 'Operator') || '-',
        valueOf(rec, 'size', 'Size') || '-',
        valueOf(rec, 'status', 'Status') || '-'
      ].join('\t'))
      .join('\n');
  }
  if (state.activeBottomTab === 'proxies') {
    return (Array.isArray(state.proxies) ? state.proxies : [])
      .map((proxy) => [
        valueOf(proxy, 'type', 'Type') || '-',
        valueOf(proxy, 'bind_addr', 'BindAddr') || '-',
        valueOf(proxy, 'destination', 'Destination') || '-',
        shortID(valueOf(proxy, 'session_id', 'SessionID')) || '-',
        valueOf(proxy, 'status', 'Status') || '-'
      ].join('\t'))
      .join('\n');
  }
  if (state.activeBottomTab === 'jobs') {
    return (Array.isArray(state.jobs) ? state.jobs : [])
      .filter(isActionableJob)
      .map(({ session, task }) => [
        shortID(valueOf(session, 'id', 'ID') || valueOf(task, 'session_id', 'SessionID')) || '-',
        valueOf(task, 'id', 'ID') || '-',
        valueOf(task, 'state', 'State') || '-',
        valueOf(task, 'operator', 'Operator') || '-',
        formatTaskCommandLine(task)
      ].join('\t'))
      .join('\n');
  }
  return $('event-log').textContent || '';
}

function clearActiveTerminalTab() {
  if (state.activeBottomTab === 'event-log') {
    state.events = [];
    renderEventLog();
    return;
  }
  if (state.activeBottomTab.startsWith('session:')) {
    const sessionID = state.activeBottomTab.slice('session:'.length);
    state.consoles.set(sessionID, []);
    renderSessionConsole(sessionID);
    return;
  }
  if (state.activeBottomTab === 'proxy-terminal') {
    state.proxyTerminal = [];
    renderProxyTerminal();
  }
}

function openSettingsModal() {
  $('theme-select').value = state.uiTheme;
  $('settings-status').textContent = '';
  setModalVisible('settings-modal', true);
}

function saveSettings() {
  const theme = $('theme-select').value === 'light' ? 'light' : 'dark';
  state.uiTheme = theme;
  saveUITheme(theme);
  applyUITheme(theme);
  setModalVisible('settings-modal', false);
  appendEvent(`theme changed: ${theme === 'light' ? 'classic light' : 'dark gold'}`);
}

function openPlaybookDialog(mode = 'new', playbookID = '') {
  const playbook = mode === 'edit'
    ? state.playbooks.find((item) => item.id === playbookID)
    : null;
  state.editingPlaybook = playbook?.id || '';
  $('playbook-dialog-title').textContent = playbook ? `Edit Playbook: ${playbook.name}` : 'New Playbook';
  $('playbook-name').value = playbook?.name || '';
  $('playbook-delay').value = String(playbook?.delaySeconds || 0);
  $('playbook-on-error').value = playbook?.stopOnError === false ? 'continue' : 'stop';
  renderPlaybookStepEditor(playbook ? normalizedPlaybookSteps(playbook) : [{ command: 'sysinfo', args: '' }]);
  $('playbook-status').textContent = '';
  setModalVisible('playbook-modal', true);
  $('playbook-name').focus();
}

function renderPlaybookStepEditor(steps) {
  const root = $('playbook-steps');
  root.innerHTML = '';
  const normalized = Array.isArray(steps) && steps.length ? steps : [{ command: 'sysinfo', args: '' }];
  normalized.forEach((step, index) => {
    const row = document.createElement('div');
    row.className = 'playbook-step';
    row.innerHTML = `
      <div class="playbook-step-number">${index + 1}</div>
      <div class="playbook-command-cell">
        <label>Command
          <input class="playbook-command" value="${escapeHTML(step.command || '')}" placeholder="type to filter commands">
        </label>
        <div class="playbook-command-menu hidden"></div>
      </div>
      <label>Arguments
        <input class="playbook-args" value="${escapeHTML(step.args || '')}" placeholder="optional arguments">
      </label>
      <button type="button" class="danger playbook-remove-step">Remove</button>
    `;
    const commandInput = row.querySelector('.playbook-command');
    commandInput.addEventListener('input', () => showPlaybookCommandMenu(row));
    commandInput.addEventListener('focus', () => showPlaybookCommandMenu(row));
    commandInput.addEventListener('blur', () => {
      commandInput.value = normalizeCatalogCommand(commandInput.value);
      setTimeout(() => hidePlaybookCommandMenu(row), 120);
    });
    commandInput.addEventListener('keydown', (event) => handlePlaybookCommandKey(event, row));
    row.querySelector('.playbook-remove-step').addEventListener('click', () => {
      row.remove();
      renumberPlaybookSteps();
    });
    root.appendChild(row);
  });
  renumberPlaybookSteps();
}

function renumberPlaybookSteps() {
  document.querySelectorAll('#playbook-steps .playbook-step-number').forEach((el, index) => {
    el.textContent = String(index + 1);
  });
}

function showPlaybookCommandMenu(row) {
  const input = row.querySelector('.playbook-command');
  const menu = row.querySelector('.playbook-command-menu');
  if (!input || !menu) return;
  const commands = filteredCommandCatalog(input.value);
  if (!commands.length) {
    menu.classList.add('hidden');
    menu.innerHTML = '';
    return;
  }
  menu.innerHTML = commands.map((command, index) => `
    <button type="button" data-command="${escapeHTML(command)}" class="${index === 0 ? 'active' : ''}">
      <span>${escapeHTML(command)}</span>
      <small>${escapeHTML(commandCatalogLabel(command).replace(command, '').trim())}</small>
    </button>
  `).join('');
  menu.querySelectorAll('button[data-command]').forEach((button) => {
    button.addEventListener('mousedown', (event) => {
      event.preventDefault();
      choosePlaybookCommand(row, button.dataset.command);
    });
  });
  menu.classList.remove('hidden');
}

function hidePlaybookCommandMenu(row) {
  row.querySelector('.playbook-command-menu')?.classList.add('hidden');
}

function choosePlaybookCommand(row, command) {
  const input = row.querySelector('.playbook-command');
  if (!input) return;
  input.value = normalizeCatalogCommand(command);
  hidePlaybookCommandMenu(row);
  row.querySelector('.playbook-args')?.focus();
}

function activePlaybookCommandButton(menu) {
  return menu?.querySelector('button.active') || null;
}

function movePlaybookCommandActive(menu, direction) {
  const buttons = [...(menu?.querySelectorAll('button[data-command]') || [])];
  if (!buttons.length) return;
  const current = buttons.findIndex((button) => button.classList.contains('active'));
  const next = current < 0
    ? 0
    : Math.min(buttons.length - 1, Math.max(0, current + direction));
  buttons.forEach((button, index) => button.classList.toggle('active', index === next));
  buttons[next].scrollIntoView({ block: 'nearest' });
}

function handlePlaybookCommandKey(event, row) {
  const menu = row.querySelector('.playbook-command-menu');
  if (event.key === 'ArrowDown') {
    event.preventDefault();
    showPlaybookCommandMenu(row);
    movePlaybookCommandActive(menu, 1);
    return;
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault();
    showPlaybookCommandMenu(row);
    movePlaybookCommandActive(menu, -1);
    return;
  }
  if (event.key === 'Enter' || event.key === 'Tab') {
    const active = activePlaybookCommandButton(menu);
    if (active && !menu.classList.contains('hidden')) {
      event.preventDefault();
      choosePlaybookCommand(row, active.dataset.command);
    }
    return;
  }
  if (event.key === 'Escape') {
    hidePlaybookCommandMenu(row);
  }
}

function readPlaybookEditorSteps() {
  return [...document.querySelectorAll('#playbook-steps .playbook-step')]
    .map((row) => ({
      command: normalizeCatalogCommand(row.querySelector('.playbook-command')?.value || ''),
      args: row.querySelector('.playbook-args')?.value.trim() || ''
    }))
    .filter((step) => step.command);
}

function addPlaybookEditorStep(command = 'sysinfo', args = '') {
  const steps = readPlaybookEditorSteps();
  steps.push({ command, args });
  renderPlaybookStepEditor(steps);
}

function savePlaybookFromDialog() {
  const name = $('playbook-name').value.trim();
  const steps = readPlaybookEditorSteps();
  if (!name) {
    $('playbook-status').textContent = 'playbook name is required';
    return;
  }
  if (!steps.length) {
    $('playbook-status').textContent = 'add at least one command';
    return;
  }
  const record = {
    id: state.editingPlaybook || makeID('playbook'),
    name,
    stopOnError: $('playbook-on-error').value !== 'continue',
    delaySeconds: Math.max(0, Number($('playbook-delay').value || 0) || 0),
    steps,
    lastRun: state.playbooks.find((item) => item.id === state.editingPlaybook)?.lastRun || ''
  };
  const idx = state.playbooks.findIndex((item) => item.id === record.id);
  if (idx >= 0) {
    state.playbooks[idx] = record;
  } else {
    state.playbooks.push(record);
  }
  state.selectedPlaybook = record.id;
  state.editingPlaybook = '';
  savePlaybooks();
  renderPlaybookPanel();
  setModalVisible('playbook-modal', false);
  appendEvent(`playbook saved: ${record.name}`);
}

function deleteSelectedPlaybook() {
  const playbook = selectedPlaybook();
  if (!playbook) {
    setPlaybookPanelStatus('select a playbook first');
    return;
  }
  if (!window.confirm(`Delete playbook "${playbook.name}"?`)) return;
  state.playbooks = state.playbooks.filter((item) => item.id !== playbook.id);
  state.selectedPlaybook = state.playbooks[0]?.id || '';
  savePlaybooks();
  renderPlaybookPanel();
  setPlaybookPanelStatus(`deleted: ${playbook.name}`);
  appendEvent(`playbook deleted: ${playbook.name}`);
}

document.querySelectorAll('[data-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.action;
    const allowedDisconnectedActions = new Set(['open-login', 'open-settings', 'help']);
    if (!state.connected && !allowedDisconnectedActions.has(action)) {
      state.loginDismissed = false;
      setLoginVisible(true);
      $('password')?.focus();
      return;
    }
    switch (action) {
      case 'open-login':
        state.loginDismissed = false;
        setLoginVisible(true);
        $('password').focus();
        break;
      case 'disconnect':
        await Disconnect();
        state.connected = false;
        state.consoles.clear();
        state.restoredConsoles.clear();
        state.loginDismissed = false;
        setLoginVisible(true);
        appendEvent('disconnected');
        await refresh();
        break;
      case 'refresh':
        await refresh();
        break;
      case 'open-listeners':
        openListenerManager();
        break;
      case 'open-wasm-modules':
        openWASMManager();
        break;
      case 'open-playbooks':
        openPlaybookManager();
        break;
      case 'open-downloads':
        openDownloadsManager();
        break;
      case 'open-proxies':
        openProxiesManager();
        break;
      case 'open-jobs':
        openJobsManager();
        break;
      case 'wasm-load':
        await loadWASMModuleFromPrompt();
        break;
      case 'listener-new':
        resetListenerForm();
        break;
      case 'open-payloads':
        openPayloadDialog();
        break;
      case 'open-settings':
        openSettingsModal();
        break;
      case 'focus-sessions':
        document.querySelector('#sessions-table')?.focus();
        break;
      case 'open-session-meta':
        openSelectedSessionModal();
        break;
      case 'exit-selected':
        await exitSession(state.selectedSession);
        break;
      case 'remove-selected':
        await removeSession(state.selectedSession);
        break;
      case 'help':
        setModalVisible('help-modal', true);
        break;
    }
  });
});

document.querySelectorAll('[data-modal-close]').forEach((button) => {
  button.addEventListener('click', () => closeModal(button.dataset.modalClose));
});

document.querySelectorAll('[data-modal-minimize]').forEach((button) => {
  button.addEventListener('click', () => minimizeModal(button.dataset.modalMinimize));
});

document.querySelectorAll('[data-modal-maximize]').forEach((button) => {
  button.addEventListener('click', () => toggleModalMaximize(button.dataset.modalMaximize));
});

document.querySelectorAll('[data-session-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const actionSessionID = state.contextSession || state.selectedSession;
    closeSessionContextMenu();
    switch (button.dataset.sessionAction) {
      case 'interact':
        interactSession(actionSessionID);
        break;
      case 'note':
        state.selectedSession = actionSessionID;
        switchCommandContext(commandContextFor());
        openSelectedSessionModal();
        break;
      case 'exit':
        await exitSession(actionSessionID);
        break;
      case 'remove':
        await removeSession(actionSessionID);
        break;
    }
  });
});

document.querySelectorAll('[data-session-color]').forEach((button) => {
  button.addEventListener('click', () => {
    const actionSessionID = state.contextSession || state.selectedSession;
    closeSessionContextMenu();
    setSessionColor(actionSessionID, button.dataset.sessionColor);
  });
});

document.querySelectorAll('[data-terminal-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.terminalAction;
    closeTerminalContextMenu();
    switch (action) {
      case 'copy-selection':
        await copyText(selectedTerminalText());
        break;
      case 'copy-tab':
        await copyText(activeTabOutput());
        break;
      case 'clear-tab':
        clearActiveTerminalTab();
        break;
    }
  });
});

document.querySelectorAll('[data-input-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.inputAction;
    closeCommandInputContextMenu();
    switch (action) {
      case 'cut':
        await cutCommandInputSelection();
        break;
      case 'copy':
        await copyCommandInputSelection();
        break;
      case 'paste':
        await pasteIntoCommandInput();
        break;
      case 'select-all':
        selectAllCommandInput();
        break;
    }
  });
});

document.querySelectorAll('[data-listener-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.listenerPanelAction;
    const name = selectedListenerName();
    switch (action) {
      case 'add':
        resetListenerForm();
        break;
      case 'edit':
        if (!name) {
          const message = 'select a listener first';
          appendEvent(message);
          setListenerPanelStatus(message);
          return;
        }
        editListener(name);
        break;
      case 'remove':
        if (!name) {
          const message = 'select a listener first';
          appendEvent(message);
          setListenerPanelStatus(message);
          return;
        }
        try {
          setListenerPanelStatus(`removing listener ${name}...`);
          await StopListener(name);
          removeListenerFromSnapshot(name);
          appendEvent(`listener removed: ${name}`);
          setListenerPanelStatus(`listener removed: ${name}`);
          await refresh();
          activateTab('listeners');
        } catch (err) {
          const message = `listener remove failed: ${err}`;
          showListenerActionError(message);
        }
        break;
      case 'help':
        setModalVisible('help-modal', true);
        break;
    }
  });
});

document.querySelectorAll('[data-wasm-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.wasmPanelAction;
    switch (action) {
      case 'load':
        await loadWASMModuleFromPrompt();
        break;
      case 'unload':
        unloadSelectedWASMModule();
        break;
      case 'reload':
        await reloadSelectedWASMModule();
        break;
      case 'help':
        showScriptHelp();
        break;
    }
  });
});

document.querySelectorAll('[data-playbook-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.playbookPanelAction;
    switch (action) {
      case 'new':
        openPlaybookDialog('new');
        break;
      case 'edit': {
        const playbook = selectedPlaybook();
        if (!playbook) {
          setPlaybookPanelStatus('select a playbook first');
          return;
        }
        openPlaybookDialog('edit', playbook.id);
        break;
      }
      case 'delete':
        deleteSelectedPlaybook();
        break;
      case 'run':
        await runSelectedPlaybook();
        break;
      case 'help':
        window.alert([
          'Playbooks',
          '',
          'Playbooks run a saved list of commands against the selected session.',
          '',
          'Commands are queued one at a time.',
          'Results appear in the normal Beacon terminal.',
          'Imported script commands are available in the command picker after loading their JSON/module.',
          '',
          'Recommended workflow:',
          '  1. Select a Beacon session.',
          '  2. Modules > Playbooks.',
          '  3. New, add commands and arguments.',
          '  4. Run.'
        ].join('\n'));
        break;
    }
  });
});

document.querySelectorAll('[data-download-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.downloadPanelAction;
    switch (action) {
      case 'sync':
        {
          const rec = selectedDownloadRecord();
          if (!rec) {
            appendEvent('select a download first');
            return;
          }
          try {
            const path = await SyncDownload(valueOf(rec, 'id', 'ID'));
            appendEvent(`download synced: ${path}`);
            await loadDownloads();
          } catch (err) {
            appendEvent(`download sync failed: ${err}`);
          }
        }
        break;
      case 'delete': {
        const rec = selectedDownloadRecord();
        if (!rec) {
          appendEvent('select a download first');
          return;
        }
        const name = valueOf(rec, 'name', 'Name') || valueOf(rec, 'local_path', 'LocalPath');
        if (!window.confirm(`Delete downloaded file record "${name}"?`)) return;
        try {
          await DeleteDownload(valueOf(rec, 'id', 'ID'));
          appendEvent(`download deleted: ${name}`);
          state.selectedDownload = '';
          await loadDownloads();
        } catch (err) {
          appendEvent(`download delete failed: ${err}`);
        }
        break;
      }
      case 'help':
        window.alert([
          'Downloads',
          '',
          'Use from a Beacon terminal:',
          '  download <remote-path>',
          '  upload <local-path> [remote-path]',
          '',
          'Rangoon queues chunked download tasks, saves chunks on the server, and records progress in the Downloads tab.',
          'Sync Files copies the selected server-side file to this operator machine.',
          'Delete Files removes completed download records/files; active downloads are marked cancelled.',
          '',
          'Uploads still run from the Beacon terminal. If remote-path is omitted, Rangoon uploads to the current Beacon working directory using the local filename.'
        ].join('\n'));
        break;
    }
  });
});

document.querySelectorAll('[data-proxy-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.proxyPanelAction;
    switch (action) {
      case 'terminal':
        openProxyTerminal();
        break;
      case 'stop': {
        const stopped = await StopSocks();
        appendEvent(stopped ? 'socks stopped' : 'socks listener not running');
        if (stopped) {
          state.proxies = [];
          state.proxyError = '';
          state.selectedProxy = '';
          renderProxiesPanel();
        }
        await loadProxies();
        break;
      }
      case 'refresh':
        await loadProxies();
        break;
      case 'help':
        window.alert([
          'Proxy Pivots',
          '',
          'Current implementation shows server-side SOCKS pivots.',
          'Open Terminal to run local commands through proxychains4/proxychains from inside Rangoon.',
          'Rangoon uses the normal proxychains config. It does not generate or edit config files.',
          'Users should add the SOCKS listener manually, for example: socks5 127.0.0.1 1080',
          '',
          'Start:',
          '  Type from a Beacon terminal: socks [port]',
          '',
          'Stop:',
          '  Click Stop',
          '  or type: socks stop',
          '',
          'Reverse port forward jobs are agent-side tasks. Use the Jobs panel or Beacon terminal:',
          '  rportfwd <bind-port> <dest-host> <dest-port>',
          '  rportfwd stop <bind-port>'
        ].join('\n'));
        break;
    }
  });
});

document.querySelectorAll('[data-jobs-panel-action]').forEach((button) => {
  button.addEventListener('click', async () => {
    const action = button.dataset.jobsPanelAction;
    switch (action) {
      case 'refresh':
        await loadJobs();
        break;
      case 'cancel': {
        const rec = selectedJobRecord();
        if (!rec) {
          appendEvent('select a job first');
          return;
        }
        const sessionID = valueOf(rec.session, 'id', 'ID') || valueOf(rec.task, 'session_id', 'SessionID');
        const taskID = valueOf(rec.task, 'id', 'ID');
        const stateName = valueOf(rec.task, 'state', 'State');
        if (stateName !== 'queued') {
          appendEvent(`job ${taskID} is ${stateName}; only queued tasks can be cancelled`);
          return;
        }
        try {
          await CancelTask(sessionID, taskID);
          appendEvent(`job cancelled: ${taskID}`);
          state.selectedJob = '';
          await loadJobs();
        } catch (err) {
          appendEvent(`job cancel failed: ${err}`);
        }
        break;
      }
      case 'exit': {
        const rec = selectedJobRecord();
        if (!rec) {
          appendEvent('select a job first');
          return;
        }
        const sessionID = valueOf(rec.session, 'id', 'ID') || valueOf(rec.task, 'session_id', 'SessionID');
        if (!window.confirm(`Queue agent exit for session ${shortID(sessionID)}?`)) return;
        await exitSession(sessionID);
        state.selectedJob = '';
        await loadJobs();
        break;
      }
      case 'help':
        window.alert([
          'Jobs',
          '',
          'Shows queued, sent, and running task records for live sessions.',
          '',
          'Cancel Queued only cancels tasks that have not been delivered to the agent yet.',
          'Sent/running tasks may already be executing and cannot be safely cancelled from the server.',
          "Exit Session queues the normal agent exit task for the selected job's session.",
          '',
          'OS process termination should be a separate explicit process action, not a Jobs action.',
          '',
          'Beacon terminal commands:',
          '  jobs',
          '  tasks',
          '  jobkill <task-id>'
        ].join('\n'));
        break;
    }
  });
});

document.addEventListener('click', (event) => {
  if (!event.target.closest('#session-menu')) closeSessionContextMenu();
  if (!event.target.closest('#terminal-menu')) closeTerminalContextMenu();
  if (!event.target.closest('#command-input-menu')) closeCommandInputContextMenu();
});

$('event-log').addEventListener('contextmenu', (event) => {
  if (state.activeBottomTab === 'listeners') return;
  event.preventDefault();
  closeSessionContextMenu();
  openTerminalContextMenu(event.clientX, event.clientY);
});

$('command-input').addEventListener('contextmenu', (event) => {
  event.preventDefault();
  event.stopPropagation();
  closeSessionContextMenu();
  closeTerminalContextMenu();
  openCommandInputContextMenu(event.clientX, event.clientY);
});

$('command-input').addEventListener('keydown', async (event) => {
  if (event.key === 'Tab' || event.code === 'Tab' || event.keyCode === 9 || event.which === 9) {
    event.preventDefault();
    event.stopPropagation();
    resetCommandHistoryCursor();
    completeCommandInput();
    return;
  }

  const historyDirection = commandHistoryDirection(event);
  if (historyDirection !== 0) {
    event.preventDefault();
    event.stopPropagation();
    navigateCommandHistory(historyDirection);
    return;
  }
  if (event.key !== 'Enter') {
    resetCommandHistoryCursor();
  }

  const mod = event.metaKey || event.ctrlKey;
  if (!mod) return;
  const key = event.key.toLowerCase();
  switch (key) {
    case 'a':
      event.preventDefault();
      selectAllCommandInput();
      break;
    case 'c':
      event.preventDefault();
      await copyCommandInputSelection();
      break;
    case 'x':
      event.preventDefault();
      await cutCommandInputSelection();
      break;
    case 'v':
      event.preventDefault();
      await pasteIntoCommandInput();
      break;
  }
}, true);

document.addEventListener('keydown', (event) => {
  if (event.key !== 'Escape') return;
  closeSessionContextMenu();
  closeTerminalContextMenu();
  closeCommandInputContextMenu();
  for (const id of ['listener-modal', 'payload-modal', 'session-modal', 'settings-modal', 'help-modal', 'script-help-modal', 'playbook-modal']) {
    setModalVisible(id, false);
  }
});

document.querySelectorAll('#bottom-tabs button').forEach((button) => {
  button.addEventListener('click', () => activateTab(button.dataset.tab));
});

enableDraggableDialogs();
enableWorkspaceSplitter();
enableColumnResize('#sessions-table');
enableColumnResize('.listener-grid');

$('login-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  await connect();
});

$('listener-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  await saveListener();
});

$('payload-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  await generatePayload();
});

$('session-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  await saveSessionMeta();
});

$('settings-form').addEventListener('submit', (event) => {
  event.preventDefault();
  saveSettings();
});

$('playbook-form').addEventListener('submit', (event) => {
  event.preventDefault();
  savePlaybookFromDialog();
});

$('playbook-add-step').addEventListener('click', () => addPlaybookEditorStep());

$('command-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const line = $('command-input').value.trim();
  if (!line) return;
  rememberCommand(state.commandContext, line);
  $('command-input').value = '';
  state.commandDrafts.set(state.commandContext, '');
  if (state.activeBottomTab === 'proxy-terminal') {
    await runProxyTerminalCommand(line);
    return;
  }
  await runCommand(line);
});

EventsOn('rangoon:result', async (ev) => {
  const eventType = valueOf(ev, 'event_type', 'EventType');
  if (eventType === 'terminal') {
    const sessionID = valueOf(ev, 'session_id', 'SessionID');
    const operator = valueOf(ev, 'operator', 'Operator') || '';
    if (!sessionID || operator === state.operatorName) return;
    const entry = {
      line: valueOf(ev, 'line', 'Line') || '',
      type: valueOf(ev, 'line_type', 'LineType') || 'output',
      at: valueOf(ev, 'at', 'At') || new Date().toISOString(),
      operator
    };
    if (!entry.line) return;
    if (entry.type === 'command') rememberCommand(`session:${sessionID}`, extractCommandFromTerminalLine(entry.line));
    if (!state.consoles.has(sessionID)) state.consoles.set(sessionID, []);
    state.consoles.get(sessionID).push(entry);
    ensureSessionTab(sessionID);
    if (state.activeBottomTab === `session:${sessionID}`) renderSessionConsole(sessionID);
    return;
  }
  const sessionID = valueOf(ev, 'session_id', 'SessionID');
  const taskID = valueOf(ev, 'task_id', 'TaskID');
  const data = valueOf(ev, 'data', 'Data');
  const error = valueOf(ev, 'error', 'Error');
  const operator = valueOf(ev, 'operator', 'Operator') || '';
  appendEvent(`result ${shortID(sessionID)} ${taskID}`);
  const persist = !operator || operator === state.operatorName;
  appendConsole(sessionID, `[*] [${taskID}] ${error ? `error: ${error}` : data}`, error ? 'error' : 'output', persist, operator);
  updateCWDFromResult(sessionID, taskID, data, error);
  handlePlaybookTaskResult(sessionID, taskID, error);
  await loadDownloads();
});

const commandInput = $('command-input');
commandInput.autocapitalize = 'none';
commandInput.autocorrect = 'off';
commandInput.spellcheck = false;

appendEvent('rangoon-ui ready');
refresh();
setInterval(refresh, 5000);
setInterval(updateSessionTimeColumns, 1000);
