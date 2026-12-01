export interface PreparedMedia {
  id: string;
  version: number;
  kind: "image" | "audio";
  role: string;
  url: string;
  mimeType: string;
  expectedBytes?: number;
  expiresAt?: string;
}

export interface MediaLimits {
  maxAssetBytes: number;
  maxTotalBytes: number;
  concurrency: number;
  perRequestTimeoutMs: number;
  totalTimeoutMs: number;
}

export interface Preparation {
  target: { id: string; version: number; kind: "lesson" | "diagnostic" };
  activityKind: "question" | "teaching" | "diagnostic";
  composition?: "question" | "teaching" | "mixed";
  questionCount?: number;
  resources: PreparedMedia[];
  limits: MediaLimits;
}

export const defaultMediaLimits: MediaLimits = {
  maxAssetBytes: 24 * 1024 * 1024, maxTotalBytes: 96 * 1024 * 1024, concurrency: 3,
  perRequestTimeoutMs: 30_000, totalTimeoutMs: 180_000,
};

function key(resource: PreparedMedia): string {
  return JSON.stringify([resource.id, resource.version]);
}

export function releaseMedia(cache: Map<string, ReadyMedia>): void {
  for (const item of cache.values()) URL.revokeObjectURL(item.objectURL);
  cache.clear();
}

export interface ReadyMedia {
  objectURL: string;
  bytes: number;
  descriptor: PreparedMedia;
}

async function verifyPlayable(objectURL: string, kind: PreparedMedia["kind"], signal: AbortSignal): Promise<void> {
  signal.throwIfAborted();
  const element = kind === "image" ? new Image() : new Audio();
  try {
    await new Promise<void>((resolve, reject) => {
      const cleanup = () => {
        element.removeEventListener("load", success);
        element.removeEventListener("canplay", success);
        element.removeEventListener("error", failure);
        signal.removeEventListener("abort", abort);
      };
      const success = () => { cleanup(); resolve(); };
      const failure = () => { cleanup(); reject(new Error("Media could not be decoded.")); };
      const abort = () => { cleanup(); reject(signal.reason); };
      element.addEventListener(kind === "image" ? "load" : "canplay", success);
      element.addEventListener("error", failure);
      signal.addEventListener("abort", abort, { once: true });
      element.src = objectURL;
    });
  } finally {
    element.removeAttribute("src");
  }
}

const limitValue = (value: number, maximum: number) =>
  Number.isSafeInteger(value) && value > 0 ? Math.min(value, maximum) : maximum;

export async function prepareMedia(
  resources: PreparedMedia[],
  advertised: MediaLimits,
  cache: Map<string, ReadyMedia>,
  signal: AbortSignal,
  progress: (loaded: number, total: number) => void,
  decode = verifyPlayable,
): Promise<void> {
  const limits = {
    maxAssetBytes: limitValue(advertised.maxAssetBytes, defaultMediaLimits.maxAssetBytes),
    maxTotalBytes: limitValue(advertised.maxTotalBytes, defaultMediaLimits.maxTotalBytes),
    concurrency: limitValue(advertised.concurrency, defaultMediaLimits.concurrency),
    perRequestTimeoutMs: limitValue(advertised.perRequestTimeoutMs, defaultMediaLimits.perRequestTimeoutMs),
    totalTimeoutMs: limitValue(advertised.totalTimeoutMs, defaultMediaLimits.totalTimeoutMs),
  };
  const unique = new Map<string, PreparedMedia>();
  for (const resource of resources) {
    const identity = key(resource);
    const previous = unique.get(identity);
    if (previous && (resource.kind !== previous.kind || resource.mimeType !== previous.mimeType ||
        resource.url !== previous.url || resource.expectedBytes !== previous.expectedBytes)) {
      throw new Error("Conflicting media descriptors.");
    }
    unique.set(identity, resource);
  }

  const expired = (resource: PreparedMedia) => resource.expiresAt !== undefined &&
    !(Date.parse(resource.expiresAt) > Date.now());
  for (const [identity, item] of cache) {
    const requested = unique.get(identity);
    if (!requested || expired(requested) || expired(item.descriptor) ||
      requested.mimeType !== item.descriptor.mimeType || requested.kind !== item.descriptor.kind ||
      (requested.expectedBytes !== undefined && requested.expectedBytes !== item.bytes)) {
      URL.revokeObjectURL(item.objectURL);
      cache.delete(identity);
    }
  }
  const jobs = [...unique.entries()].filter(([identity]) => !cache.has(identity));
  let bytes = [...cache.values()].reduce((sum, item) => sum + item.bytes, 0);
  if (bytes > limits.maxTotalBytes) throw new Error("Preparation exceeds the media limit.");
  progress(cache.size, unique.size);

  const stop = new AbortController();
  const preparationSignal = AbortSignal.any([signal, stop.signal, AbortSignal.timeout(limits.totalTimeoutMs)]);
  let next = 0;

  async function load(identity: string, descriptor: PreparedMedia) {
    preparationSignal.throwIfAborted();
    if (expired(descriptor)) throw new Error("Media authorization expired. Refresh the lesson to retry.");
    const url = new URL(descriptor.url, window.location.href);
    const sameOrigin = url.origin === window.location.origin && descriptor.url.startsWith("/") && !descriptor.url.startsWith("//");
    if (!sameOrigin && (url.protocol !== "https:" || url.username || url.password)) throw new Error("Invalid media URL.");
    const requestSignal = AbortSignal.any([preparationSignal, AbortSignal.timeout(limits.perRequestTimeoutMs)]);
    const response = await fetch(url, {
      credentials: sameOrigin ? "same-origin" : "omit", redirect: "error", method: "GET", signal: requestSignal,
    });
    const mime = response.headers.get("Content-Type")?.split(";")[0]?.trim().toLowerCase();
    const declared = response.headers.get("Content-Length");
    const length = declared === null ? undefined : Number(declared);
    if (response.status !== 200 || mime !== descriptor.mimeType || !response.body ||
        (length !== undefined && (!Number.isSafeInteger(length) || length < 1 || length > limits.maxAssetBytes)) ||
        (descriptor.expectedBytes !== undefined && length !== undefined && length !== descriptor.expectedBytes)) {
      await response.body?.cancel().catch(() => undefined);
      throw new Error("Media did not provide a usable complete response.");
    }

    const reader = response.body.getReader();
    const chunks: ArrayBuffer[] = [];
    let size = 0;
    let accepted = false;
    let objectURL: string | undefined;
    try {
      while (true) {
        const chunk = await reader.read();
        requestSignal.throwIfAborted();
        if (chunk.done) break;
        size += chunk.value.byteLength;
        bytes += chunk.value.byteLength;
        if (size > limits.maxAssetBytes || bytes > limits.maxTotalBytes) throw new Error("Preparation exceeds the media limit.");
        chunks.push(new Uint8Array(chunk.value).buffer);
      }
      if (size === 0 || (descriptor.expectedBytes !== undefined && descriptor.expectedBytes !== size) ||
        (length !== undefined && length !== size)) throw new Error("Media bytes are incomplete.");
      objectURL = URL.createObjectURL(new Blob(chunks, { type: mime }));
      await decode(objectURL, descriptor.kind, requestSignal);
      requestSignal.throwIfAborted();
      if (expired(descriptor)) throw new Error("Media authorization expired. Refresh the lesson to retry.");
      cache.set(identity, { objectURL, bytes: size, descriptor });
      accepted = true;
      progress(cache.size, unique.size);
    } finally {
      if (!accepted) {
        bytes -= size;
        if (objectURL) URL.revokeObjectURL(objectURL);
        await reader.cancel().catch(() => undefined);
      }
      reader.releaseLock();
    }
  }

  async function worker() {
    while (next < jobs.length) {
      const job = jobs[next++];
      if (!job) return;
      try { await load(...job); } catch (error) {
        if (!stop.signal.aborted) stop.abort(error);
        throw error;
      }
    }
  }

  preparationSignal.throwIfAborted();
  const results = await Promise.allSettled(Array.from({ length: Math.min(limits.concurrency, jobs.length) }, worker));
  const failed = results.find((result) => result.status === "rejected");
  if (failed) throw stop.signal.reason ?? failed.reason;
  preparationSignal.throwIfAborted();
}
