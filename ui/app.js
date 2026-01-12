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
const themeToggle = document.getElementById('theme-toggle');
const jsonHighlight = document.getElementById('json-highlight');
const jsonInputWrapper = textarea ? textarea.closest('.json-input-wrapper') : null;
const resizeHandle = document.getElementById('panel-resize');
const drawerToggle = document.getElementById('drawer-toggle');
const drawerClose = document.getElementById('drawer-close');
const searchInput = document.getElementById('search-input');
const caseToggle = document.getElementById('case-toggle');
let playgroundTimer = null;
let searchTimer = null;
let searchAbortController = null;
let caseSensitive = false;
let lastPickedOffset = null;
let highlightFrame = null;
let resizeFrame = null;
let pendingPanelHeight = null;
const utf8Encoder = typeof TextEncoder !== 'undefined' ? new TextEncoder() : null;
const drawerStorageKey = 'pathfinder-drawer-open';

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

const themeStorageKey = 'pathfinder-theme';
const themes = ['tokyo-light', 'tokyo-midnight'];

function applyTheme(theme, persist = true) {
    const safeTheme = themes.includes(theme) ? theme : themes[0];
    document.documentElement.setAttribute('data-theme', safeTheme);
    if (themeToggle) {
        themeToggle.setAttribute('aria-pressed', safeTheme === 'tokyo-midnight' ? 'true' : 'false');
    }
    if (persist) {
        try {
            localStorage.setItem(themeStorageKey, safeTheme);
        } catch (error) {
            // Ignore storage errors.
        }
    }
}

function initTheme() {
    let stored = null;
    try {
        stored = localStorage.getItem(themeStorageKey);
    } catch (error) {
        stored = null;
    }
    if (stored && themes.includes(stored)) {
        applyTheme(stored, false);
        return;
    }
    const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    applyTheme(prefersDark ? 'tokyo-midnight' : 'tokyo-light', false);
}

if (themeToggle) {
    themeToggle.addEventListener('click', () => {
        const current = document.documentElement.getAttribute('data-theme');
        const next = current === 'tokyo-midnight' ? 'tokyo-light' : 'tokyo-midnight';
        applyTheme(next);
    });
}

function setDrawerOpen(open, persist = true) {
    document.body.classList.toggle('drawer-collapsed', !open);
    if (drawerToggle) {
        drawerToggle.setAttribute('aria-pressed', open ? 'true' : 'false');
    }
    if (persist) {
        try {
            localStorage.setItem(drawerStorageKey, open ? 'true' : 'false');
        } catch (error) {
            // Ignore storage errors.
        }
    }
}

function initDrawer() {
    let stored = null;
    try {
        stored = localStorage.getItem(drawerStorageKey);
    } catch (error) {
        stored = null;
    }
    if (stored === 'false') {
        setDrawerOpen(false, false);
        return;
    }
    setDrawerOpen(true, false);
}

if (drawerToggle) {
    drawerToggle.addEventListener('click', () => {
        const isOpen = !document.body.classList.contains('drawer-collapsed');
        setDrawerOpen(!isOpen);
    });
}

if (drawerClose) {
    drawerClose.addEventListener('click', () => {
        setDrawerOpen(false);
    });
}

initTheme();
initDrawer();
updateJsonHighlight();
syncJsonHighlight();
initPanelResize();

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
    updateJsonSelectionState();
});
textarea.addEventListener('select', updateJsonSelectionState);
textarea.addEventListener('mouseup', updateJsonSelectionState);
textarea.addEventListener('blur', () => {
    if (jsonInputWrapper) {
        jsonInputWrapper.classList.remove('has-selection');
    }
});
textarea.addEventListener('input', () => {
    scheduleJsonHighlight();
    schedulePlaygroundUpdate();
    updateJsonSelectionState();
});
textarea.addEventListener('scroll', syncJsonHighlight);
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
    updateJsonHighlight();
    syncJsonHighlight();
});

exampleBtn.addEventListener('click', () => {
    textarea.value = exampleJSON;
    lastPickedOffset = null;
    schedulePlaygroundUpdate();
    updateJsonHighlight();
    syncJsonHighlight();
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

// Search: Auto-search on input
if (searchInput) {
    searchInput.addEventListener('input', scheduleSearch);
}

// Case sensitivity toggle
if (caseToggle) {
    caseToggle.addEventListener('click', () => {
        caseSensitive = !caseSensitive;
        caseToggle.setAttribute('aria-pressed', caseSensitive ? 'true' : 'false');
        if (searchInput && searchInput.value.trim()) {
            scheduleSearch();
        }
    });
}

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
    const charOffset = textarea.selectionStart;
    const byteOffset = getByteOffset(textarea.value, charOffset);

    // Debug logging
    console.log('=== Click Debug ===');
    console.log('Character offset:', charOffset);
    console.log('Byte offset:', byteOffset);
    console.log('Character at position:', textarea.value[charOffset]);
    console.log('Context:', textarea.value.substring(Math.max(0, charOffset - 20), Math.min(textarea.value.length, charOffset + 20)));

    await requestPaths(byteOffset);
}

async function requestPaths(offset) {
    const rawJson = textarea.value;

    if (!rawJson.trim()) {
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
                json: rawJson,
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
    const rawJson = textarea.value;
    const resultDiv = document.getElementById(resultId);

    if (!rawJson.trim()) {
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
                json: rawJson,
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

function compactJson(rawValue) {
    if (typeof rawValue !== 'string') {
        return '';
    }
    if (rawValue.length > 200000) {
        return rawValue;
    }
    try {
        return JSON.stringify(JSON.parse(rawValue));
    } catch (error) {
        return rawValue;
    }
}

function updateJsonSelectionState() {
    if (!jsonInputWrapper) {
        return;
    }
    const hasSelection = textarea.selectionStart !== textarea.selectionEnd;
    jsonInputWrapper.classList.toggle('has-selection', hasSelection);
}

function getByteOffset(text, codeUnitOffset) {
    if (!text || codeUnitOffset <= 0) {
        return 0;
    }
    if (codeUnitOffset >= text.length) {
        codeUnitOffset = text.length;
    }

    // Fast path: check if the string is pure ASCII up to the offset
    let isPureASCII = true;
    for (let i = 0; i < codeUnitOffset && isPureASCII; i++) {
        if (text.charCodeAt(i) >= 128) {
            isPureASCII = false;
        }
    }

    // For pure ASCII, byte offset equals character offset
    if (isPureASCII) {
        return codeUnitOffset;
    }

    // For non-ASCII, manually count UTF-8 bytes without creating substrings
    let byteCount = 0;
    for (let i = 0; i < codeUnitOffset; i++) {
        const code = text.charCodeAt(i);

        // Handle UTF-16 surrogate pairs (characters beyond U+FFFF)
        if (code >= 0xD800 && code <= 0xDBFF) {
            // High surrogate - check for valid low surrogate
            if (i + 1 < codeUnitOffset) {
                const next = text.charCodeAt(i + 1);
                if (next >= 0xDC00 && next <= 0xDFFF) {
                    // Valid surrogate pair encodes to 4 bytes in UTF-8
                    byteCount += 4;
                    i++; // Skip the low surrogate in next iteration
                    continue;
                }
            }
        }

        // Calculate UTF-8 byte length for this character
        if (code < 0x80) {
            byteCount += 1; // 1-byte character (ASCII)
        } else if (code < 0x800) {
            byteCount += 2; // 2-byte character
        } else {
            byteCount += 3; // 3-byte character
        }
    }

    return byteCount;
}

function highlightJson(source) {
    if (typeof source !== 'string') {
        return '';
    }

    const maxHighlightLength = 200000;
    if (source.length > maxHighlightLength) {
        return escapeHtml(source);
    }

    let output = '';
    let buffer = '';
    let i = 0;
    const length = source.length;

    const flushBuffer = () => {
        if (!buffer) {
            return;
        }
        output += escapeHtml(buffer);
        buffer = '';
    };

    while (i < length) {
        const ch = source[i];

        if (ch === '"') {
            flushBuffer();
            let j = i + 1;
            let escaped = false;
            while (j < length) {
                const cj = source[j];
                if (escaped) {
                    escaped = false;
                    j++;
                    continue;
                }
                if (cj === '\\') {
                    escaped = true;
                    j++;
                    continue;
                }
                if (cj === '"') {
                    j++;
                    break;
                }
                j++;
            }
            const rawString = source.slice(i, j);
            let k = j;
            while (k < length && /\s/.test(source[k])) {
                k++;
            }
            const isKey = k < length && source[k] === ':';
            const className = isKey ? 'json-key' : 'json-string';
            output += `<span class="${className}">${escapeHtml(rawString)}</span>`;
            i = j;
            continue;
        }

        if (ch === '-' || (ch >= '0' && ch <= '9')) {
            flushBuffer();
            let j = i + 1;
            while (j < length && /[0-9eE+\-.]/.test(source[j])) {
                j++;
            }
            const rawNumber = source.slice(i, j);
            output += `<span class="json-number">${escapeHtml(rawNumber)}</span>`;
            i = j;
            continue;
        }

        if (source.startsWith('true', i)) {
            flushBuffer();
            output += '<span class="json-boolean">true</span>';
            i += 4;
            continue;
        }

        if (source.startsWith('false', i)) {
            flushBuffer();
            output += '<span class="json-boolean">false</span>';
            i += 5;
            continue;
        }

        if (source.startsWith('null', i)) {
            flushBuffer();
            output += '<span class="json-null">null</span>';
            i += 4;
            continue;
        }

        if (ch === '{' || ch === '}' || ch === '[' || ch === ']' || ch === ',' || ch === ':') {
            flushBuffer();
            output += `<span class="json-punc">${escapeHtml(ch)}</span>`;
            i++;
            continue;
        }

        buffer += ch;
        i++;
    }

    flushBuffer();
    return output;
}

function updateJsonHighlight() {
    if (!jsonHighlight) {
        return;
    }
    const value = textarea.value || '';
    const highlighted = highlightJson(value);
    jsonHighlight.innerHTML = highlighted + (value.endsWith('\n') ? '\n' : '');
}

function syncJsonHighlight() {
    if (!jsonHighlight) {
        return;
    }
    jsonHighlight.scrollTop = textarea.scrollTop;
    jsonHighlight.scrollLeft = textarea.scrollLeft;
}

function scheduleJsonHighlight() {
    if (!jsonHighlight) {
        return;
    }
    if (highlightFrame) {
        return;
    }
    highlightFrame = window.requestAnimationFrame(() => {
        highlightFrame = null;
        updateJsonHighlight();
        syncJsonHighlight();
    });
}

function initPanelResize() {
    if (!resizeHandle) {
        return;
    }

    resizeHandle.addEventListener('pointerdown', (event) => {
        event.preventDefault();
        resizeHandle.setPointerCapture(event.pointerId);
        const startY = event.clientY;
        const startHeight = getPanelHeight();

        document.body.classList.add('resizing-panels');

        const handleMove = (moveEvent) => {
            const delta = moveEvent.clientY - startY;
            const nextHeight = clampPanelHeight(startHeight + delta);
            schedulePanelHeight(nextHeight);
        };

        const handleUp = () => {
            document.body.classList.remove('resizing-panels');
            resizeHandle.releasePointerCapture(event.pointerId);
            window.removeEventListener('pointermove', handleMove);
            window.removeEventListener('pointerup', handleUp);
            window.removeEventListener('pointercancel', handleUp);
        };

        window.addEventListener('pointermove', handleMove);
        window.addEventListener('pointerup', handleUp);
        window.addEventListener('pointercancel', handleUp);
    });
}

function getPanelHeight() {
    const computed = getComputedStyle(document.documentElement).getPropertyValue('--panel-height');
    const value = parseFloat(computed);
    return Number.isNaN(value) ? 500 : value;
}

function clampPanelHeight(height) {
    const minHeight = 280;
    return Math.max(minHeight, height);
}

function schedulePanelHeight(height) {
    pendingPanelHeight = height;
    if (resizeFrame) {
        return;
    }
    resizeFrame = window.requestAnimationFrame(() => {
        resizeFrame = null;
        if (pendingPanelHeight === null) {
            return;
        }
        document.documentElement.style.setProperty('--panel-height', `${pendingPanelHeight}px`);
        pendingPanelHeight = null;
    });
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
        updateJsonHighlight();
        syncJsonHighlight();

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
    const rawJson = textarea.value;

    if (!rawJson.trim() || !path) {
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
                json: rawJson,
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
        let parsedValue = null;
        let hasParsed = false;
        try {
            parsedValue = JSON.parse(result.value);
            displayValue = JSON.stringify(parsedValue, null, 2);
            hasParsed = true;
        } catch (e) {
            // Not JSON, display as-is
        }

        html += '<div class="result-value">';
        html += highlightJson(displayValue);
        html += '</div>';

        const rawValue = hasParsed ? JSON.stringify(parsedValue) : compactJson(result.value);
        if (rawValue !== displayValue) {
            html += '<div class="result-raw">';
            html += '<div class="result-raw-label">Raw:</div>';
            html += highlightJson(rawValue);
            html += '</div>';
        }
    } else {
        html += '<div class="result-value result-empty">Path does not exist in the JSON</div>';
    }

    playgroundResult.innerHTML = html;
    playgroundResult.className = 'playground-result has-result';
}

// Search functionality
function scheduleSearch() {
    if (searchTimer) {
        clearTimeout(searchTimer);
    }

    if (searchAbortController) {
        searchAbortController.abort();
        searchAbortController = null;
    }

    const query = searchInput.value.trim();
    const json = textarea.value.trim();

    if (!query || !json) {
        pathItemsContainer.innerHTML = '<div class="placeholder">Click anywhere in the JSON to see paths</div>';
        return;
    }

    pathItemsContainer.innerHTML = '<div class="placeholder">Searching...</div>';

    searchTimer = setTimeout(() => {
        searchTimer = null;
        performSearch(query);
    }, 250);
}

async function performSearch(query) {
    const json = textarea.value;

    if (!json.trim()) {
        pathItemsContainer.innerHTML = '<div class="placeholder">Enter some JSON first</div>';
        return;
    }

    const matches = findAllMatches(json, query);

    if (matches.length === 0) {
        pathItemsContainer.innerHTML = '<div class="placeholder">No matches found</div>';
        return;
    }

    searchAbortController = new AbortController();
    const signal = searchAbortController.signal;

    const maxMatches = 50;
    const limitedMatches = matches.slice(0, maxMatches);
    const truncated = matches.length > maxMatches;

    try {
        const results = await Promise.all(
            limitedMatches.map(async (match) => {
                try {
                    const response = await fetch(apiUrl('/api/find'), {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            json: json,
                            offset: match.byteOffset,
                            options: {
                                includePipeForm: false,
                                includeQueryTemplates: false,
                                maxPathVariants: 1,
                                preferArrayQueries: false
                            }
                        }),
                        signal: signal
                    });
                    const result = await response.json();
                    return {
                        ...match,
                        path: result.path,
                        error: result.error
                    };
                } catch (err) {
                    if (err.name === 'AbortError') {
                        throw err;
                    }
                    return { ...match, error: err.message };
                }
            })
        );

        if (signal.aborted) {
            return;
        }

        displaySearchResults(results, query, truncated, matches.length);
    } catch (err) {
        if (err.name === 'AbortError') {
            return;
        }
        pathItemsContainer.innerHTML = `<div class="error">Search error: ${escapeHtml(err.message)}</div>`;
    }
}

function findAllMatches(json, query) {
    const matches = [];
    const searchQuery = caseSensitive ? query : query.toLowerCase();
    const searchJson = caseSensitive ? json : json.toLowerCase();

    let searchStart = 0;
    while (searchStart < json.length) {
        const charIndex = searchJson.indexOf(searchQuery, searchStart);
        if (charIndex === -1) {
            break;
        }

        const byteOffset = getByteOffset(json, charIndex);
        const contextStart = Math.max(0, charIndex - 15);
        const contextEnd = Math.min(json.length, charIndex + query.length + 15);
        let context = json.substring(contextStart, contextEnd);
        if (contextStart > 0) context = '...' + context;
        if (contextEnd < json.length) context = context + '...';

        matches.push({
            charIndex: charIndex,
            byteOffset: byteOffset,
            matchedText: json.substring(charIndex, charIndex + query.length),
            context: context
        });

        searchStart = charIndex + 1;
    }

    return matches;
}

function displaySearchResults(results, query, truncated, totalMatches) {
    const validResults = results.filter(r => r.path && !r.error);
    const uniquePaths = new Map();

    for (const result of validResults) {
        if (!uniquePaths.has(result.path)) {
            uniquePaths.set(result.path, []);
        }
        uniquePaths.get(result.path).push(result);
    }

    // Detect array patterns and generate "collect all" paths
    const collectAllPaths = findCollectAllPaths(Array.from(uniquePaths.keys()));

    let html = '';

    if (truncated) {
        html += `<div class="search-info">Showing first ${results.length} of ${totalMatches} matches</div>`;
    } else {
        html += `<div class="search-info">${validResults.length} match${validResults.length !== 1 ? 'es' : ''} for "${escapeHtml(query)}"</div>`;
    }

    // Show "collect all" paths first if any
    for (const collectPath of collectAllPaths) {
        const encodedPath = encodeURIComponent(collectPath);
        const itemId = 'path-' + Math.random().toString(36).slice(2, 11);

        html += `
            <div class="path-item collect-all">
                <span class="label">Collect all</span>
                <code>${escapeHtml(collectPath)}</code>
                <div class="search-context">Returns all matching values</div>
                <div class="actions">
                    <div class="action-group">
                        <button class="copy-btn" data-path="${encodedPath}">Copy</button>
                        <button class="playground-btn" data-path="${encodedPath}">Play</button>
                    </div>
                </div>
                <div id="${itemId}" class="auto-test" data-path="${encodedPath}">
                    <div class="test-result">Checking...</div>
                </div>
            </div>
        `;
    }

    for (const [path, pathResults] of uniquePaths) {
        const displayPath = path === '' ? '(root)' : path;
        const encodedPath = encodeURIComponent(path);
        const itemId = 'path-' + Math.random().toString(36).slice(2, 11);

        html += `
            <div class="path-item search-result">
                <span class="label">Search result</span>
                <code>${escapeHtml(displayPath)}</code>
                <div class="search-context">${escapeHtml(pathResults[0].context)}</div>
                <div class="actions">
                    <div class="action-group">
                        <button class="copy-btn" data-path="${encodedPath}">Copy</button>
                        <button class="playground-btn" data-path="${encodedPath}">Play</button>
                    </div>
                </div>
                <div id="${itemId}" class="auto-test" data-path="${encodedPath}">
                    <div class="test-result">Checking...</div>
                </div>
            </div>
        `;
    }

    if (!html || uniquePaths.size === 0) {
        html = '<div class="placeholder">No valid paths found</div>';
    }

    pathItemsContainer.innerHTML = html;
    runAutoTests();
}

// Find patterns like array.0.field, array.1.field and generate array.#.field
function findCollectAllPaths(paths) {
    const collectPaths = new Set();

    const indexPattern = /^(.+)\.(\d+)\.(.+)$/;
    const indexPatternEnd = /^(.+)\.(\d+)$/;

    const groupedByPattern = new Map();

    for (const path of paths) {
        let match = path.match(indexPattern);
        if (match) {
            const [, prefix, , suffix] = match;
            const pattern = `${prefix}.#.${suffix}`;
            if (!groupedByPattern.has(pattern)) {
                groupedByPattern.set(pattern, []);
            }
            groupedByPattern.get(pattern).push(path);
            continue;
        }

        match = path.match(indexPatternEnd);
        if (match) {
            const [, prefix] = match;
            const pattern = `${prefix}.#`;
            if (!groupedByPattern.has(pattern)) {
                groupedByPattern.set(pattern, []);
            }
            groupedByPattern.get(pattern).push(path);
        }
    }

    for (const [pattern, matchingPaths] of groupedByPattern) {
        if (matchingPaths.length >= 2) {
            collectPaths.add(pattern);
        }
    }

    return Array.from(collectPaths);
}
