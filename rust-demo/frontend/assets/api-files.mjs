function filename(disposition, fallback) {
  const header = disposition ?? '';
  let name;
  const extended = /(?:^|;)\s*filename\*=UTF-8'[^']*'([^;]+)/i.exec(header);
  if (extended) {
    try { name = decodeURIComponent(extended[1].trim()); } catch { /* Fall back to filename. */ }
  }
  const plain = /(?:^|;)\s*filename=(?:"((?:\\.|[^"\\])*)"|([^;]+))/i.exec(header);
  name ??= plain?.[1]?.replace(/\\(.)/g, '$1') ?? plain?.[2]?.trim() ?? fallback;
  const clean = String(name).replace(/[\\/<>:"|?*]/g, '_')
    .replace(/\p{C}/gu, '').trim().replace(/^[.]+|[. ]+$/g, '').slice(0, 180);
  if (!clean || /^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i.test(clean)) return 'download';
  return clean;
}

// Save original/exported content as an attachment. Never insert it into the DOM.
export function saveDownload({ data, disposition }, fallback = 'download') {
  if (!(data instanceof Blob)) throw new TypeError('A file response is required');
  const url = URL.createObjectURL(data);
  const anchor = document.createElement('a');
  try {
    anchor.href = url;
    anchor.download = filename(disposition, fallback);
    anchor.rel = 'noopener';
    document.body.append(anchor);
    anchor.click();
  } finally {
    anchor.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
}
