// browser_cdp_control.js
// Controls Chrome via DevTools Protocol over WebSocket
// Usage:
//   node browser_cdp_control.js ws://127.0.0.1:45671/devtools/page/<TARGET_ID> <command> [args]

const WebSocket = require('ws');

const wsUrl = process.argv[2];
const command = process.argv[3];
const targetId = wsUrl.split('/').pop();

if (!wsUrl || !command) {
  console.error('Usage: node browser_cdp_control.js <ws_url> <command> [args]');
  process.exit(1);
}

// Build CDP commands
function buildCmd(method, params = {}) {
  return { id: Math.floor(Math.random() * 100000), method, params };
}

// HTTP API fallback for screenshots
async function fetchHttp(path) {
  return new Promise((resolve, reject) => {
    http.get(`http://127.0.0.1:45671${path}`, res => {
      let data = '';
      res.on('data', c => data += c);
      res.on('end', () => resolve(data));
    }).on('error', reject);
  });
}

const ws = new WebSocket(wsUrl);
let id = 0;
const pending = new Map();

ws.on('open', async () => {
  console.error(`[connected to ${wsUrl.slice(0, 50)}...]`);

  // Wait for page load
  await new Promise(r => setTimeout(r, 2000));

  const sendCmd = (method, params = {}) => new Promise((resolve, reject) => {
    const cid = ++id;
    pending.set(cid, { resolve, reject });
    ws.send(JSON.stringify({ id: cid, method, params }));
  });

  ws.on('message', data => {
    const msg = JSON.parse(data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) reject(new Error(msg.error.message));
      else resolve(msg.result);
    }
  });

  try {
    switch (command) {
      case 'eval': {
        const expression = process.argv[4];
        const result = await sendCmd('Runtime.evaluate', { expression, returnByValue: true });
        console.log(JSON.stringify(result, null, 2));
        break;
      }

      case 'find_phone': {
        // Multiple selector candidates
        const expr = `
          (() => {
            const candidates = Array.from(document.querySelectorAll('input, textarea, [contenteditable]'));
            const found = candidates.filter(el => {
              const text = (el.placeholder || el.name || el.id || el.getAttribute('aria-label') || '').toLowerCase();
              return /celular|teléfono|telefono|phone|cel|mobile|num/i.test(text) || el.type === 'tel';
            });
            return found.map(el => ({
              tag: el.tagName,
              type: el.type,
              name: el.name,
              id: el.id,
              placeholder: el.placeholder,
              ariaLabel: el.getAttribute('aria-label'),
              className: el.className?.slice(0, 80) || '',
              outerHTML: el.outerHTML.slice(0, 200)
            }));
          })()
        `;
        const result = await sendCmd('Runtime.evaluate', { expression: expr, returnByValue: true });
        console.log(JSON.stringify(result.result?.value || [], null, 2));
        break;
      }

      case 'type_phone': {
        const phone = process.argv[4] || '987654321';
        // Find input by candidates + dispatch input event to update React state
        const expr = `
          (() => {
            const candidates = Array.from(document.querySelectorAll('input, textarea'));
            const target = candidates.find(el => {
              const text = (el.placeholder || el.name || el.id || el.getAttribute('aria-label') || '').toLowerCase();
              return /celular|teléfono|telefono|phone|cel|mobile|num/i.test(text) || el.type === 'tel';
            });
            if (!target) return { error: 'No celular field found', count: candidates.length };
            const nativeInputValueSetter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set;
            nativeInputValueSetter.call(target, '${phone}');
            target.dispatchEvent(new Event('input', { bubbles: true }));
            target.dispatchEvent(new Event('change', { bubbles: true }));
            return {
              success: true,
              target: {
                tag: target.tagName,
                name: target.name,
                id: target.id,
                value: target.value
              }
            };
          })()
        `;
        const result = await sendCmd('Runtime.evaluate', { expression: expr, returnByValue: true });
        console.log(JSON.stringify(result.result?.value, null, 2));
        break;
      }

      case 'screenshot': {
        const result = await sendCmd('Page.captureScreenshot', { format: 'png' });
        const path = process.argv[4] || '/home/braka/Systems/OVAV/.runtime-staging/browser/screenshot.png';
        require('fs').writeFileSync(path, Buffer.from(result.data, 'base64'));
        console.log(JSON.stringify({ saved: path, bytes: result.data.length }));
        break;
      }

      case 'url': {
        const result = await sendCmd('Runtime.evaluate', { expression: 'window.location.href', returnByValue: true });
        console.log(JSON.stringify(result.result?.value));
        break;
      }

      case 'title': {
        const result = await sendCmd('Runtime.evaluate', { expression: 'document.title', returnByValue: true });
        console.log(JSON.stringify(result.result?.value));
        break;
      }

      default:
        console.error(`Unknown command: ${command}`);
        console.error('Available: eval, find_phone, type_phone, screenshot, url, title');
    }
  } catch (e) {
    console.error('ERROR:', e.message);
  }

  ws.close();
});

ws.on('error', e => {
  console.error('WS ERROR:', e.message);
  process.exit(1);
});
