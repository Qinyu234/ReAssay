import { expect, test } from '@playwright/test';

test('shell palette, theme, rendered preview and pinned read-only work', async ({ page }) => {
  await page.goto('/w/files');

  await expect(page.locator('.app-shell')).toBeVisible();
  await expect(page.locator('.rail-btn')).toHaveCount(6);

  await page.getByRole('button', { name: 'Command palette' }).click();
  await expect(page.getByRole('dialog', { name: 'Command palette' })).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog', { name: 'Command palette' })).toBeHidden();

  await page.keyboard.press('Control+k');
  await expect(page.getByRole('dialog', { name: 'Command palette' })).toBeVisible();
  await page.keyboard.press('Escape');

  await page.getByRole('button', { name: /Switch to dark theme/i }).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  await page.getByRole('button', { name: /Switch to light theme/i }).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');

  await page.getByRole('button', { name: 'Rendered' }).click();
  await expect(page.locator('.rendered-markdown h1')).toContainText('Demo Workspace');

  await page.goto('/s/s_01');
  await page.locator('.scrub-tick').first().click();
  await expect(page.locator('.notice--pinned')).toBeVisible();
  await expect(page.locator('.composer textarea')).toBeDisabled();
});
