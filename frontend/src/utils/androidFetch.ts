import { Call } from '@wailsio/runtime';

interface AndroidResponse {
  status: number;
  headers: Record<string, string>;
  body: string | null;
}

function encodeBody(bytes: Uint8Array): string {
  let binary = '';
  for (let offset = 0; offset < bytes.length; offset += 32768) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + 32768));
  }
  return btoa(binary);
}

// Only the Android host inserts this capability into the bundled index.
// Desktop, iOS and regular browsers keep their original fetch implementation.
export function installAndroidFetch() {
  const meta = document.querySelector<HTMLMetaElement>('meta[name="mrrss-android"]');
  const key = meta?.content;
  if (!key || window !== window.top) return;
  meta.remove();
  const original = window.fetch.bind(window);
  window.fetch = async (input, init) => {
    const url = new URL(input instanceof Request ? input.url : input, location.href);
    if (url.origin !== location.origin || !url.pathname.startsWith('/api/')) {
      return original(input, init);
    }
    const request = new Request(input, init);
    const signal = request.signal;
    function checkAbort() {
      if (signal.aborted) throw signal.reason ?? new DOMException('Aborted', 'AbortError');
    }
    checkAbort();
    const body = request.body ? encodeBody(new Uint8Array(await request.arrayBuffer())) : '';
    checkAbort();
    const call = Call.ByName(
      'MrRSS/internal/mobileapi.Transport.Fetch',
      key,
      request.method,
      url.pathname + url.search,
      request.headers.get('Content-Type') || '',
      body
    );
    const cancel = () => void call.cancel();
    signal.addEventListener('abort', cancel, { once: true });
    try {
      const result: AndroidResponse = await call;
      const bytes = result.body ? Uint8Array.from(atob(result.body), (c) => c.charCodeAt(0)) : null;
      return new Response(bytes, { status: result.status, headers: result.headers });
    } finally {
      signal.removeEventListener('abort', cancel);
      checkAbort();
    }
  };
}
