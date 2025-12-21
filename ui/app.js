// DOM elements
const textarea = document.getElementById('json-input');
const resultsDiv = document.getElementById('path-results');
const pathItemsContainer = document.getElementById('path-items-container');
const optPipe = document.getElementById('opt-pipe');
const optQuery = document.getElementById('opt-query');
const formatBtn = document.getElementById('format-btn');
const clearBtn = document.getElementById('clear-btn');
const exampleBtn = document.getElementById('example-btn');
const manualPathInput = document.getElementById('manual-path-input');
const playgroundResult = document.getElementById('playground-result');
let playgroundTimer = null;
let lastPickedOffset = null;

function normalizeApiBase(base) {
    return base.replace(/\/+$/, '');
}

function resolveApiBase() {
    const url = new URL(window.location.href);
    const paramBase = url.searchParams.get('api');
    if (paramBase) {
        return normalizeApiBase(paramBase);
    }

    if (window.PATHFINDER_API_BASE) {
        return normalizeApiBase(window.PATHFINDER_API_BASE);
    }

    return '';
}

const apiBase = resolveApiBase();
const apiUrl = (path) => (apiBase ? `${apiBase}${path}` : path);

const exampleJSON = `{
  "name": {"first": "Tom", "last": "Anderson"},
  "age": 37,
  "children": ["Sara", "Alex", "Jack"],
  "fav.movie": "Deer Hunter",
  "friends": [
    {"first": "Dale", "last": "Murphy", "age": 44, "nets": ["ig", "fb", "tw"]},
    {"first": "Roger", "last": "Craig", "age": 68, "nets": ["fb", "tw"]},
    {"first": "Jane", "last": "Murphy", "age": 47, "nets": ["ig", "tw"]}
  ]
}`;

// Event listeners
textarea.addEventListener('click', handleClick);
textarea.addEventListener('keyup', (e) => {
    // Handle click on keyup as well for keyboard navigation
    if (e.key === 'ArrowLeft' || e.key === 'ArrowRight' || e.key === 'ArrowUp' || e.key === 'ArrowDown') {
        handleClick(e);
    }
});
textarea.addEventListener('input', schedulePlaygroundUpdate);
optPipe.addEventListener('change', () => {
    if (lastPickedOffset !== null) {
        requestPaths(lastPickedOffset);
    }
});
optQuery.addEventListener('change', () => {
    if (lastPickedOffset !== null) {
        requestPaths(lastPickedOffset);
    }
});

formatBtn.addEventListener('click', () => {
    formatJSON();
});

clearBtn.addEventListener('click', () => {
    textarea.value = '';
    pathItemsContainer.innerHTML = '<div class="placeholder">Click anywhere in the JSON to see paths</div>';
    lastPickedOffset = null;
    clearPlaygroundResult();
});

exampleBtn.addEventListener('click', () => {
    textarea.value = exampleJSON;
    lastPickedOffset = null;
    schedulePlaygroundUpdate();
});

// Auto-format on paste
textarea.addEventListener('paste', (e) => {
    // Use setTimeout to allow the paste to complete first
    setTimeout(() => {
        formatJSON(true); // true = silent mode (don't show errors)
    }, 10);
});

// Playground: Auto-run path tests
manualPathInput.addEventListener('input', schedulePlaygroundUpdate);

function schedulePlaygroundUpdate() {
    if (playgroundTimer) {
        clearTimeout(playgroundTimer);
    }

    const path = manualPathInput.value.trim();
    const json = textarea.value.trim();

    if (!path || !json) {
        clearPlaygroundResult();
        return;
    }

    playgroundTimer = setTimeout(() => {
        playgroundTimer = null;
        executeManualPath();
    }, 250);
}

function clearPlaygroundResult() {
    playgroundResult.innerHTML = '';
    playgroundResult.className = 'playground-result';
}

// Main click handler
async function handleClick() {
    const offset = textarea.selectionStart;
    await requestPaths(offset);
}

async function requestPaths(offset) {
    const json = textarea.value.trim();

    if (!json) {
        pathItemsContainer.innerHTML = '<div class="placeholder">Enter some JSON first</div>';
        lastPickedOffset = null;
        return;
    }

    lastPickedOffset = offset;

    try {
        const response = await fetch(apiUrl('/api/find'), {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                json: json,
                offset: offset,
                options: {
                    includePipeForm: optPipe.checked,
                    includeQueryTemplates: optQuery.checked,
                    maxPathVariants: 10,
                    preferArrayQueries: false
                }
            })
        });

        const result = await response.json();
        displayResults(result);
    } catch (error) {
        pathItemsContainer.innerHTML = `<div class="error">Error: ${error.message}</div>`;
    }
}

// Display results
function displayResults(result) {
    if (result.error) {
        pathItemsContainer.innerHTML = `<div class="error">${escapeHtml(result.error)}</div>`;
        return;
    }

    let html = '';

    // Primary path
    if (typeof result.path === 'string') {
        html += createPathItem(result.path, 'primary', true);
    }

    // Alternatives
    if (Array.isArray(result.alternatives)) {
        result.alternatives.forEach((alt) => {
            if (!alt || typeof alt.path !== 'string') {
                return;
            }

            const description = typeof alt.description === 'string' ? alt.description : 'Alternative';
            html += createPathItem(alt.path, description, false);
        });
    }

    if (!html) {
        html = '<div class="placeholder">No path generated (root element?)</div>';
    }

    pathItemsContainer.innerHTML = html;
    runAutoTests();
}

// Create a path item HTML
function createPathItem(path, description, isPrimary) {
    const safePath = typeof path === 'string' ? path : '';
    const displayPath = safePath === '' ? '(root)' : safePath;
    const safeDescription = typeof description === 'string' ? description : 'Path';
    const encodedPath = encodeURIComponent(safePath);

    // Determine path type class based on description
    let typeClass = '';
    const descLower = safeDescription.toLowerCase();
    if (descLower.includes('pipe')) {
        typeClass = 'pipe-form';
    } else if (descLower.includes('query')) {
        typeClass = 'query-template';
    }

    const itemClass = isPrimary ? 'path-item primary' : `path-item ${typeClass}`.trim();
    const itemId = 'path-' + Math.random().toString(36).substr(2, 9);

    return `
        <div class="${itemClass}">
            <span class="label">${formatLabel(safeDescription)}</span>
            <code>${escapeHtml(displayPath)}</code>
            <div class="actions">
                <div class="action-group">
                    <button class="copy-btn" data-path="${encodedPath}">
                        Copy
                    </button>
                    <button class="playground-btn" data-path="${encodedPath}">
                        Play
                    </button>
                </div>
            </div>
            <div id="${itemId}" class="auto-test" data-path="${encodedPath}">
                <div class="test-result">Checking...</div>
            </div>
        </div>
    `;
}

// Copy path to clipboard
function copyPath(path, button) {
    navigator.clipboard.writeText(path).then(() => {
        const originalText = button.innerHTML;
        button.innerHTML = 'Copied!';
        button.classList.add('copied');

        setTimeout(() => {
            button.innerHTML = originalText;
            button.classList.remove('copied');
        }, 2000);
    }).catch(err => {
        alert('Failed to copy: ' + err);
    });
}

// Test path with gjson
async function testPath(path, resultId) {
    const json = textarea.value.trim();
    const resultDiv = document.getElementById(resultId);

    if (!json) {
        resultDiv.innerHTML = '<div class="test-result error">No JSON to test against</div>';
        return;
    }

    try {
        const response = await fetch(apiUrl('/api/test'), {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                json: json,
                path: path
            })
        });

        const result = await response.json();

        if (result.error) {
            resultDiv.innerHTML = `<div class="test-result error">Error: ${escapeHtml(result.error)}</div>`;
        } else if (result.exists) {
            const valuePreview = result.value.length > 100
                ? result.value.substring(0, 100) + '...'
                : result.value;
            resultDiv.innerHTML = `
                <div class="test-label">Value</div>
                <div class="test-result">
                    <strong>${escapeHtml(valuePreview)}</strong>
                </div>
            `;
        } else {
            resultDiv.innerHTML = '<div class="test-result error">Path does not exist</div>';
        }
    } catch (error) {
        resultDiv.innerHTML = `<div class="test-result error">Test failed: ${escapeHtml(error.message)}</div>`;
    }
}

// Utility: Convert to sentence case
function toSentenceCase(text) {
    if (!text || typeof text !== 'string') return text;

    // Convert to lowercase and capitalize first letter
    const lower = text.toLowerCase();
    return lower.charAt(0).toUpperCase() + lower.slice(1);
}

// Utility: Escape HTML
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatLabel(text) {
    if (!text || typeof text !== 'string') {
        return '';
    }

    const segments = [];
    let buffer = '';
    let inCode = false;

    for (let i = 0; i < text.length; i++) {
        const ch = text[i];
        if (ch === '\\' && i + 1 < text.length && text[i + 1] === '`') {
            buffer += '`';
            i++;
            continue;
        }
        if (ch === '`') {
            segments.push({ text: buffer, code: inCode });
            buffer = '';
            inCode = !inCode;
            continue;
        }
        buffer += ch;
    }

    segments.push({ text: buffer, code: inCode });

    return segments.map((segment) => {
        const safeText = escapeHtml(segment.text);
        if (segment.code) {
            return `<span class="label-code">${safeText}</span>`;
        }
        return safeText;
    }).join('');
}

pathItemsContainer.addEventListener('click', (event) => {
    const button = event.target.closest('button');
    if (!button || !pathItemsContainer.contains(button)) {
        return;
    }

    const encodedPath = button.dataset.path;
    if (encodedPath === undefined) {
        return;
    }

    const path = decodeURIComponent(encodedPath);

    if (button.classList.contains('copy-btn')) {
        copyPath(path, button);
        return;
    }

    if (button.classList.contains('playground-btn')) {
        manualPathInput.value = path;
        schedulePlaygroundUpdate();
        manualPathInput.focus();
    }
});

function runAutoTests() {
    const slots = pathItemsContainer.querySelectorAll('.auto-test');
    slots.forEach((slot) => {
        const encodedPath = slot.dataset.path;
        if (!encodedPath) {
            return;
        }
        const path = decodeURIComponent(encodedPath);
        testPath(path, slot.id);
    });
}

// Format JSON with proper indentation
function formatJSON(silent = false) {
    const json = textarea.value.trim();

    if (!json) {
        if (!silent) {
            alert('No JSON to format');
        }
        return;
    }

    try {
        // Parse and re-stringify with 2-space indentation
        const parsed = JSON.parse(json);
        const formatted = JSON.stringify(parsed, null, 2);

        // Preserve cursor position relative to content
        const cursorPos = textarea.selectionStart;
        textarea.value = formatted;

        // Try to maintain approximate cursor position
        if (cursorPos < formatted.length) {
            textarea.setSelectionRange(cursorPos, cursorPos);
        }

        schedulePlaygroundUpdate();

        if (!silent) {
            // Visual feedback
            formatBtn.innerHTML = 'Formatted!';
            setTimeout(() => {
                formatBtn.innerHTML = 'Format';
            }, 2000);
        }
    } catch (error) {
        if (!silent) {
            alert('Invalid JSON: ' + error.message);
        }
    }
}

// Execute manual GJSON path in playground
async function executeManualPath() {
    const path = manualPathInput.value.trim();
    const json = textarea.value.trim();

    if (!json || !path) {
        clearPlaygroundResult();
        return;
    }

    try {
        const response = await fetch(apiUrl('/api/test'), {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                json: json,
                path: path
            })
        });

        const result = await response.json();
        displayPlaygroundResult(result, path);
    } catch (error) {
        playgroundResult.innerHTML = `<div class="result-error">Error: ${escapeHtml(error.message)}</div>`;
        playgroundResult.className = 'playground-result has-error';
    }
}

// Display playground result
function displayPlaygroundResult(result, path) {
    if (result.error) {
        playgroundResult.innerHTML = `<div class="result-error">${escapeHtml(result.error)}</div>`;
        playgroundResult.className = 'playground-result has-error';
        return;
    }

    let html = '<div class="result-header">';
    html += `<span class="result-type">Path: ${escapeHtml(path)}</span>`;
    html += `<span class="result-exists ${result.exists}">${result.exists ? 'Exists' : 'Not Found'}</span>`;
    html += '</div>';

    if (result.exists) {
        // Try to pretty-print if it's JSON
        let displayValue = result.value;
        try {
            const parsed = JSON.parse(result.value);
            displayValue = JSON.stringify(parsed, null, 2);
        } catch (e) {
            // Not JSON, display as-is
        }

        html += '<div class="result-value">';
        html += escapeHtml(displayValue);
        html += '</div>';

        if (result.value !== displayValue) {
            html += '<div class="result-raw">';
            html += '<div class="result-raw-label">Raw:</div>';
            html += escapeHtml(result.value);
            html += '</div>';
        }
    } else {
        html += '<div class="result-value" style="color: #999; font-style: italic;">Path does not exist in the JSON</div>';
    }

    playgroundResult.innerHTML = html;
    playgroundResult.className = 'playground-result has-result';
}
