import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App'
import PreviewPage from './pages/PreviewPage'

function previewRequested(): boolean {
  if (typeof window === 'undefined') return false
  return window.location.hash.startsWith('#preview') || window.location.pathname.endsWith('/preview')
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>{previewRequested() ? <PreviewPage /> : <App />}</StrictMode>,
)
