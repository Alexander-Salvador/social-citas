import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import './index.css'

// PWA service worker registration
if ('serviceWorker' in navigator) {
  import('virtual:pwa-register').then(({ registerSW }) => {
    registerSW({
      onNeedRefresh() {
        if (confirm('Nueva versión disponible. ¿Actualizar?')) {
          location.reload()
        }
      },
      onOfflineReady() {
        console.log('App lista para funcionar offline')
      },
    })
  }).catch(() => {
    // PWA not available in dev mode without build
  })
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
)
