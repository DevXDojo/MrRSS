import { afterEach, expect, it, vi } from 'vitest';
import { installAndroidFetch } from './androidFetch';

const byName = vi.hoisted(() => vi.fn());
vi.mock('@wailsio/runtime', () => ({ Call: { ByName: byName } }));

afterEach(() => {
  vi.unstubAllGlobals();
  byName.mockReset();
  document.head.querySelector('meta[name="mrrss-android"]')?.remove();
});

function bootstrap() {
  const meta = document.createElement('meta');
  meta.name = 'mrrss-android';
  meta.content = 'test-capability';
  document.head.append(meta);
  installAndroidFetch();
}

it('keeps browser fetch untouched and never sends remote URLs to the native API', async () => {
  const original = vi.fn(async () => new Response('external'));
  vi.stubGlobal('fetch', original);
  installAndroidFetch();
  expect(window.fetch).toBe(original);
  bootstrap();
  await window.fetch('https://example.org/api/feeds');
  expect(original).toHaveBeenCalledOnce();
  expect(byName).not.toHaveBeenCalled();
});

it('forwards a UTF-8 body and encoded query and returns the backend error status', async () => {
  vi.stubGlobal('fetch', vi.fn());
  bootstrap();
  byName.mockResolvedValue({
    status: 409,
    headers: { 'Content-Type': 'application/json' },
    body: btoa('{"error":true}'),
  });
  const response = await window.fetch(location.origin + '/api/feeds/batch?a=A%2BB', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '周末',
  });
  expect(byName).toHaveBeenCalledWith(
    'MrRSS/internal/mobileapi.Transport.Fetch',
    'test-capability',
    'POST',
    '/api/feeds/batch?a=A%2BB',
    'application/json',
    btoa(String.fromCharCode(...new TextEncoder().encode('周末')))
  );
  expect(response.status).toBe(409);
  expect(await response.json()).toEqual({ error: true });
});
