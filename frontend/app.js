// Global state
let editor = null;
let features = [];
let currentFeature = null;
let originalCode = '';

// Initialize the application
window.addEventListener('DOMContentLoaded', async () => {
    try {
        await loadFeatures();
        await initializeEditor();
        setupEventListeners();
        hideLoading();
    } catch (error) {
        console.error('Initialization error:', error);
        showError('Failed to initialize application: ' + error.message);
    }
});

// Load features from API
async function loadFeatures() {
    try {
        const response = await fetch('/api/features');
        if (!response.ok) throw new Error('Failed to load features');
        
        features = await response.json();
        renderFeatureList(features);
        
        // Load first feature by default
        if (features.length > 0) {
            selectFeature(features[0]);
        }
    } catch (error) {
        console.error('Error loading features:', error);
        throw error;
    }
}

// Render feature list in sidebar
function renderFeatureList(featuresToRender) {
    const featureList = document.getElementById('feature-list');
    featureList.innerHTML = '';
    
    featuresToRender.forEach(feature => {
        const li = document.createElement('li');
        li.className = 'feature-item';
        li.dataset.id = feature.id;
        
        li.innerHTML = `
            <div class="feature-item-title">${feature.title}</div>
            <div class="feature-item-category">${feature.category}</div>
        `;
        
        li.addEventListener('click', () => selectFeature(feature));
        featureList.appendChild(li);
    });
}

// Select a feature
function selectFeature(feature) {
    currentFeature = feature;
    originalCode = feature.code;
    
    // Update UI
    document.getElementById('feature-title').textContent = feature.title;
    document.getElementById('feature-description').textContent = feature.description;
    
    // Update active state in sidebar
    document.querySelectorAll('.feature-item').forEach(item => {
        item.classList.toggle('active', item.dataset.id === feature.id);
    });
    
    // Load code into editor
    if (editor) {
        editor.setValue(feature.code);
    }
    
    // Clear output
    clearOutput();
}

// Initialize Monaco Editor
async function initializeEditor() {
    return new Promise((resolve, reject) => {
        require.config({ 
            paths: { 
                'vs': 'https://cdnjs.cloudflare.com/ajax/libs/monaco-editor/0.45.0/min/vs' 
            } 
        });
        
        require(['vs/editor/editor.main'], function() {
            editor = monaco.editor.create(document.getElementById('editor'), {
                value: '',
                language: 'go',
                theme: 'vs-dark',
                automaticLayout: true,
                minimap: { enabled: true },
                fontSize: 14,
                lineNumbers: 'on',
                roundedSelection: false,
                scrollBeyondLastLine: false,
                readOnly: false,
                cursorStyle: 'line',
                wordWrap: 'on',
                tabSize: 4,
            });
            
            resolve();
        });
    });
}

// Setup event listeners
function setupEventListeners() {
    // Run button
    document.getElementById('run-btn').addEventListener('click', runCode);
    
    // Reset button
    document.getElementById('reset-btn').addEventListener('click', resetCode);
    
    // Clear output button
    document.getElementById('clear-output-btn').addEventListener('click', clearOutput);
    
    // Category filters
    document.querySelectorAll('.filter-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            const category = e.target.dataset.category;
            filterFeatures(category);
            
            // Update active state
            document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'));
            e.target.classList.add('active');
        });
    });
    
    // Keyboard shortcuts
    document.addEventListener('keydown', (e) => {
        // Ctrl/Cmd + Enter to run
        if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
            e.preventDefault();
            runCode();
        }
        // Ctrl/Cmd + R to reset
        if ((e.ctrlKey || e.metaKey) && e.key === 'r') {
            e.preventDefault();
            resetCode();
        }
    });
}

// Filter features by category
function filterFeatures(category) {
    if (category === 'all') {
        renderFeatureList(features);
    } else {
        const filtered = features.filter(f => f.category === category);
        renderFeatureList(filtered);
    }
}

// Run code
async function runCode() {
    const code = editor.getValue();
    const outputElement = document.getElementById('output');
    const runBtn = document.getElementById('run-btn');
    
    // Update UI
    outputElement.textContent = 'Running...';
    outputElement.className = 'output running';
    runBtn.disabled = true;
    
    try {
        const response = await fetch('/api/execute', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ code }),
        });
        
        if (!response.ok) throw new Error('Execution failed');
        
        const result = await response.json();
        
        if (result.error) {
            outputElement.textContent = result.error;
            outputElement.className = 'output error';
        } else {
            outputElement.textContent = result.output || '(no output)';
            outputElement.className = 'output success';
        }
    } catch (error) {
        outputElement.textContent = 'Error: ' + error.message;
        outputElement.className = 'output error';
    } finally {
        runBtn.disabled = false;
    }
}

// Reset code to original
function resetCode() {
    if (originalCode && editor) {
        editor.setValue(originalCode);
        clearOutput();
    }
}

// Clear output
function clearOutput() {
    const outputElement = document.getElementById('output');
    outputElement.textContent = 'Run your code to see the output here...';
    outputElement.className = 'output';
}

// Hide loading screen
function hideLoading() {
    const loading = document.getElementById('loading');
    loading.classList.add('hidden');
}

// Show error message
function showError(message) {
    const outputElement = document.getElementById('output');
    outputElement.textContent = message;
    outputElement.className = 'output error';
    hideLoading();
}



