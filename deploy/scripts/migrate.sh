#!/usr/bin/env bash
set -Eeuo pipefail

: "${DATABASE_URL:?DATABASE_URL is required}"
migrations_dir="${1:-migrations}"
test -d "$migrations_dir"

psql -X "$DATABASE_URL" -v ON_ERROR_STOP=1 >/dev/null <<'SQL'
CREATE TABLE IF NOT EXISTS public.clearsight_schema_migrations (
    filename text PRIMARY KEY,
    checksum_sha256 text NOT NULL CHECK (checksum_sha256 ~ '^[0-9a-f]{64}$'),
    applied_at timestamptz NOT NULL DEFAULT now()
);
SQL

# Only these two byte representations of the original foundation are equivalent.
# Pinning both digests keeps all other historical checksum mismatches fatal.
foundation_lf=98066df7457a54dee0fed2ab0f37180b7679e5ded6a97eddea111726980cf38f
foundation_crlf=ffff31c6eed15b5333f80bb8d55559b8c84cd73b2042a52c3bd877110a1d36ac

while IFS= read -r migration; do
  filename="$(basename "$migration")"
  if [[ ! "$filename" =~ ^[0-9]{6}_[a-z0-9_]+\.up\.sql$ ]]; then
    echo "invalid migration filename: $filename" >&2
    exit 1
  fi

  checksum="$(sha256sum < "$migration" | awk '{print $1}')"
  recorded="$(psql -XAt "$DATABASE_URL" -v ON_ERROR_STOP=1 -v filename="$filename" <<'SQL'
SELECT checksum_sha256
FROM public.clearsight_schema_migrations
WHERE filename = :'filename';
SQL
)"

  if [[ -n "$recorded" ]]; then
    if [[ "$recorded" != "$checksum" ]]; then
      if [[ "$filename" == 000001_foundation.up.sql ]] &&
         { [[ "$recorded" == "$foundation_lf" && "$checksum" == "$foundation_crlf" ]] ||
           [[ "$recorded" == "$foundation_crlf" && "$checksum" == "$foundation_lf" ]]; }; then
        echo "verified original foundation migration with alternate line endings: $filename"
        continue
      fi
      echo "checksum mismatch: $filename (recorded SHA-256 $recorded, release SHA-256 $checksum)" >&2
      exit 1
    fi
    continue
  fi

  first_statement="$(awk 'NF { print; exit }' "$migration" | tr -d '\r')"
  last_statement="$(awk 'NF { statement=$0 } END { print statement }' "$migration" | tr -d '\r')"
  transaction_markers="$(grep -Ec '^[[:space:]]*(BEGIN|COMMIT);[[:space:]]*$' "$migration" || true)"
  if [[ "$first_statement" != "BEGIN;" || "$last_statement" != "COMMIT;" || "$transaction_markers" != "2" ]]; then
    echo "migration must have one outer BEGIN/COMMIT pair: $filename" >&2
    exit 1
  fi

  transaction_file="$(mktemp)"
  trap 'rm -f "${transaction_file:-}"' EXIT
  awk '!/^[[:space:]]*(BEGIN|COMMIT);[[:space:]]*$/' "$migration" > "$transaction_file"
  cat >> "$transaction_file" <<'SQL'
INSERT INTO public.clearsight_schema_migrations(filename, checksum_sha256)
VALUES (:'filename', :'checksum');
SQL

  echo "applying $filename"
  psql -X -1 "$DATABASE_URL" -v ON_ERROR_STOP=1 -v filename="$filename" -v checksum="$checksum" \
    -f "$transaction_file" >/dev/null
  rm -f "$transaction_file"
  transaction_file=""
done < <(find "$migrations_dir" -maxdepth 1 -type f -name '*.up.sql' -print | LC_ALL=C sort)
