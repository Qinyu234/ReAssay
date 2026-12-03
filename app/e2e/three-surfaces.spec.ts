import { expect, test } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import path from 'node:path';

const screenshots = path.join(process.cwd(), 'test-results', 'screenshots');

test('three surfaces render and can be inspected with screenshots', async ({ page }) => {
  await mkdir(screenshots, { recursive: true });

  const routes = [
    ['ide-read', '/w/files'],
    ['agent-session', '/s/s_01'],
    ['workflow', '/workflow'],
    ['experiment', '/experiment'],
  ] as const;

  for (const [name, route] of routes) {
    await page.goto(route);
    await expect(page.locator('.app-shell')).toBeVisible();
    await page.screenshot({ path: path.join(screenshots, `${name}.png`), fullPage: true });
  }

  await expect(page.locator('body')).not.toContainText('@vscode/codicons');
});
