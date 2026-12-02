/**
 * Entry point.
 *
 * Boot order matters for §5.1 of the design language:
 *   1. `installTheme()` writes every token **synchronously** before React exists,
 *      so no surface can render with a fallback/light value.
 *   2. React mounts.
 *   3. `revealAfterPaint()` flips `data-booted` after two frames, fading content
 *      in *from dark* (150ms, opacity only) — never a white→dark correction.
 */

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import 'dockview/dist/styles/dockview.css';
import '@vscode/codicons/dist/codicon.css';
import '@xyflow/react/dist/style.css';
import './styles/app.css';
import './styles/components.css';
import { App } from './App';
import { GatewayProvider } from './state/gateway';
import { installTheme, revealAfterPaint } from './theme/tokens';

installTheme();

const container = document.getElementById('root');
if (!container) throw new Error('#root is missing from index.html');

createRoot(container).render(
  <StrictMode>
    <BrowserRouter>
      <GatewayProvider>
        <App />
      </GatewayProvider>
    </BrowserRouter>
  </StrictMode>,
);

revealAfterPaint();
