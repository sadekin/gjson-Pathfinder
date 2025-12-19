// DOM elements
const textarea = document.getElementById('json-input');
const resultsDiv = document.getElementById('path-results');
const optPipe = document.getElementById('opt-pipe');
const optQuery = document.getElementById('opt-query');
const formatBtn = document.getElementById('format-btn');
const clearBtn = document.getElementById('clear-btn');
const exampleBtn = document.getElementById('example-btn');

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

formatBtn.addEventListener('click', () => {
    formatJSON();
});

clearBtn.addEventListener('click', () => {
    textarea.value = '';
    resultsDiv.innerHTML = '<div class="placeholder">👆 Click anywhere in the JSON above to see paths</div>';
});

exampleBtn.addEventListener('click', () => {
    textarea.value = exampleJSON;
});

// Auto-format on paste
textarea.addEventListener('paste', (e) => {
    // Use setTimeout to allow the paste to complete first
    setTimeout(() => {
        formatJSON(true); // true = silent mode (don't show errors)
    }, 10);
});

// Main click handler
async function handleClick(e) {
    const offset = textarea.selectionStart;
    const json = textarea.value.trim();

    if (!json) {
        resultsDiv.innerHTML = '<div class="placeholder">Enter some JSON first</div>';
        return;
    }

    try {
        const response = await fetch('/api/pick', {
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
        resultsDiv.innerHTML = `<div class="error">Error: ${error.message}</div>`;
    }
}

// Display results
function displayResults(result) {
    if (result.error) {
        resultsDiv.innerHTML = `<div class="error">${escapeHtml(result.error)}</div>`;
        return;
    }

    let html = '';

    // Primary path
    if (result.path || result.path === '') {
        html += createPathItem(result.path, 'Primary Path', true);
    }

    // Alternatives
    if (result.alternatives && result.alternatives.length > 0) {
        result.alternatives.forEach(alt => {
            html += createPathItem(alt.path, alt.description, false);
        });
    }

    if (!html) {
        html = '<div class="placeholder">No path generated (root element?)</div>';
    }

    resultsDiv.innerHTML = html;
}

// Create a path item HTML
function createPathItem(path, description, isPrimary) {
    const displayPath = path || '(root)';
    const itemClass = isPrimary ? 'path-item primary' : 'path-item';
    const itemId = 'path-' + Math.random().toString(36).substr(2, 9);

    return `
        <div class="${itemClass}">
            <span class="label">${escapeHtml(description)}</span>
            <code>${escapeHtml(displayPath)}</code>
            <div class="actions">
                <button class="copy-btn" onclick="copyPath('${escapePath(path)}', this)">
                    📋 Copy
                </button>
                <button class="test-btn" onclick="testPath('${escapePath(path)}', '${itemId}')">
                    🧪 Test
                </button>
            </div>
            <div id="${itemId}"></div>
        </div>
    `;
}

// Copy path to clipboard
function copyPath(path, button) {
    navigator.clipboard.writeText(path).then(() => {
        const originalText = button.innerHTML;
        button.innerHTML = '✓ Copied!';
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
        const response = await fetch('/api/test', {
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
                <div class="test-result">
                    ✓ Path exists<br>
                    Value: <strong>${escapeHtml(valuePreview)}</strong>
                </div>
            `;
        } else {
            resultDiv.innerHTML = '<div class="test-result error">✗ Path does not exist</div>';
        }
    } catch (error) {
        resultDiv.innerHTML = `<div class="test-result error">Test failed: ${escapeHtml(error.message)}</div>`;
    }
}

// Utility: Escape HTML
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Utility: Escape path for onclick attribute
function escapePath(path) {
    return path.replace(/\\/g, '\\\\').replace(/'/g, "\\'");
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

        if (!silent) {
            // Visual feedback
            formatBtn.innerHTML = '✓ Formatted!';
            setTimeout(() => {
                formatBtn.innerHTML = '✨ Format';
            }, 2000);
        }
    } catch (error) {
        if (!silent) {
            alert('Invalid JSON: ' + error.message);
        }
    }
}
