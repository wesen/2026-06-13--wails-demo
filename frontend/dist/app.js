// MarkDown Viewer — Frontend Application Logic
//
// This file calls Go methods exposed via Wails bindings and updates the UI.
// Wails injects window.go into the WebView context at runtime.

// ---- DOM References ----
const openBtn = document.getElementById('open-btn');
const themeBtn = document.getElementById('theme-btn');
const contentDiv = document.getElementById('content');
const dropzone = document.getElementById('dropzone');
const filenameSpan = document.getElementById('filename');
const errorDiv = document.getElementById('error');

// ---- Open File Button ----
openBtn.addEventListener('click', () => {
    clearError();
    window['go']['main']['App']['OpenFile']()
        .then((html) => {
            if (html) {
                showContent(html);
            }
        })
        .catch((err) => {
            showError('Failed to open file: ' + err);
        });
});

// ---- Theme Toggle ----
themeBtn.addEventListener('click', () => {
    window['go']['main']['App']['ToggleTheme']()
        .then((theme) => {
            applyTheme(theme);
        })
        .catch((err) => {
            console.error('Failed to toggle theme:', err);
        });
});

// ---- Keyboard Shortcuts ----
document.addEventListener('keydown', (e) => {
    // Ctrl+O (or Cmd+O on Mac) to open file
    if ((e.ctrlKey || e.metaKey) && e.key === 'o') {
        e.preventDefault();
        openBtn.click();
    }
});

// ---- Drag and Drop (visual feedback only; Wails handles the event) ----
document.addEventListener('dragover', (e) => {
    e.preventDefault();
    e.stopPropagation();
    dropzone.classList.add('drag-over');
});

document.addEventListener('dragleave', (e) => {
    e.preventDefault();
    e.stopPropagation();
    dropzone.classList.remove('drag-over');
});

document.addEventListener('drop', (e) => {
    e.preventDefault();
    e.stopPropagation();
    dropzone.classList.remove('drag-over');
});

// ---- Listen for file-opened events from Go (drag-and-drop) ----
runtime.EventsOn('file-opened', (data) => {
    if (data && data.html) {
        showContent(data.html);
        filenameSpan.textContent = data.title || '';
    }
});

// ---- Helper: Display Rendered HTML ----
function showContent(html) {
    contentDiv.innerHTML = html;
    contentDiv.style.display = 'block';
    dropzone.style.display = 'none';
    clearError();

    // Update the filename display in the toolbar
    window['go']['main']['App']['GetCurrentFile']()
        .then((path) => {
            if (path) {
                const parts = path.split(/[/\\]/);
                filenameSpan.textContent = parts[parts.length - 1];
            }
        });

    // Scroll to the top of the content
    document.getElementById('main').scrollTop = 0;

    // Load recent files list
    loadRecentFiles();
}

// ---- Helper: Apply Theme ----
function applyTheme(theme) {
    document.body.setAttribute('data-theme', theme);
    themeBtn.textContent = theme === 'dark' ? '☀️ Light' : '🌙 Dark';
}

// ---- Helper: Show Error ----
function showError(message) {
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
}

// ---- Helper: Clear Error ----
function clearError() {
    errorDiv.textContent = '';
    errorDiv.style.display = 'none';
}

// ---- Helper: Load Recent Files ----
function loadRecentFiles() {
    window['go']['main']['App']['GetRecentFiles']()
        .then((files) => {
            const sidebar = document.getElementById('sidebar');
            const list = document.getElementById('recent-list');

            if (!files || files.length === 0) {
                sidebar.style.display = 'none';
                return;
            }

            // Clear existing list
            list.innerHTML = '';

            files.forEach((path) => {
                const li = document.createElement('li');
                const parts = path.split(/[/\\]/);
                li.textContent = parts[parts.length - 1];
                li.title = path;

                li.addEventListener('click', () => {
                    clearError();
                    window['go']['main']['App']['OpenFileAtPath'](path)
                        .then((html) => {
                            if (html) showContent(html);
                        })
                        .catch((err) => {
                            showError('Failed to open file: ' + err);
                        });
                });

                list.appendChild(li);
            });

            sidebar.style.display = 'block';
        });
}

// ---- Initialization ----
// Wait for the Wails runtime to be ready before running app logic
window.addEventListener('DOMContentLoaded', () => {
    const checkReady = setInterval(() => {
        if (window['go'] && window['go']['main']) {
            clearInterval(checkReady);

            // Load the current theme on startup
            window['go']['main']['App']['GetTheme']()
                .then((theme) => {
                    applyTheme(theme);
                });

            // Load recent files on startup
            loadRecentFiles();
        }
    }, 50);
});
