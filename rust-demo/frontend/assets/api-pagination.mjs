// The server owns cursor validity. Clear the cursor when the applied query changes.
export function pageQuery(applied = {}, cursor = null) {
  const { cursor: _unused, ...filters } = applied;
  if (cursor === null) return filters;
  if (typeof cursor !== 'string' || !cursor || cursor.length > 500) {
    throw new TypeError('Invalid pagination cursor');
  }
  return { ...filters, cursor };
}
