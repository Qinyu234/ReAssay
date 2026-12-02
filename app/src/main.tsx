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
