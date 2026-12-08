import { expect, test } from '@playwright/test';

test('TicketCard expandable inspection renders recorded + explicitly unrecorded approval fields without truncation', async ({
  page,
}) => {
  await page.goto('/s/s_01');
  const card = page.locator('.approval-preview').filter({ hasText: 'tk_read' }).first();
  await expect(card).toBeVisible();

  // Concrete args on the card are not truncated and not class `.truncate`.
  await expect(card.locator('.block-pre')).toContainText('read src/app.ts');
  expect(await card.locator('.truncate').count()).toBe(0);

  const details = card.locator('details.inspection--approval');
  await expect(details).toHaveCount(1);
  const summary = details.locator('summary');
  await summary.focus();
  await page.keyboard.press('Enter');
  await expect(details).toHaveJSProperty('open', true);

  const text = (await details.textContent()) ?? '';
  const requiredFields = [
    'args_json',
    'args_sha256',
    'intent',
    'wp_scopes',
    'ticket_id',
    'turn_id',
    'session_id',
    'tier',
    'is_reversible',
    'tainted_private',
    'expires_at_ms',
    'egress',
    'affected',
    'args_human',
    'args_json',
    'args_sha256',
    'intent',
  ];
  for (const field of requiredFields) expect(text).toContain(field);
  for (const field of [
    'args_json',
    'args_sha256',
    'intent',
    'wp_scopes',
    'ticket_id',
    'turn_id',
    'session_id',
    'tier',
    'is_reversible',
    'tainted_private',
    'expires_at_ms',
    'egress',
    'affected',
    'args_human',
  ]) {
    expect(text).toContain(field);
  }
  expect(text).toContain('unrecorded');
  expect(text).toContain('tk_read');
  expect(text).toContain('s_01');
  expect(text).toContain('sha_tk_read');
  expect(text).toContain('/workspace');
  expect(text).toContain('read src/app.ts');
  expect(text).not.toContain('…');
});

test('real session transcript keeps event + block inspection inline on responsive layout', async ({
  page,
}) => {
  await page.goto('/s/s_01');
  await page.setViewportSize({ width: 480, height: 800 });
  const transcript = page.locator('.transcript-body');
  await expect(transcript).toBeVisible();
  const eventDetails = transcript.locator('details.inspection--event').first();
  await expect(eventDetails).toBeAttached();
  await eventDetails.locator('summary').focus();
  await page.keyboard.press('Enter');
  await expect(eventDetails).toHaveJSProperty('open', true);
  await expect(eventDetails).toBeVisible();
  const blockDetails = transcript.locator('details.inspection--block').first();
  await blockDetails.locator('summary').focus();
  await page.keyboard.press('Enter');
  await expect(blockDetails).toHaveJSProperty('open', true);
  await expect(blockDetails).toBeVisible();
});
