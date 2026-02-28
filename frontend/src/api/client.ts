async function parseError(res: Response): Promise<string> {
  try {
    const body = await res.json();
    return body.detail || body.error || res.statusText;
  } catch {
    return res.statusText;
  }
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(path);
  if (!res.ok) {
    throw new Error(await parseError(res));
  }
  return res.json() as Promise<T>;
}

export async function apiPost(
  path: string,
  params: object = {}
): Promise<unknown> {
  const url = new URL(path, window.location.origin);
  for (const [k, v] of Object.entries(params) as [
    string,
    number | string | undefined
  ][]) {
    if (v !== undefined) url.searchParams.set(k, String(v));
  }
  const res = await fetch(url.toString(), { method: "POST" });
  if (!res.ok) {
    throw new Error(await parseError(res));
  }
  return res.json();
}
