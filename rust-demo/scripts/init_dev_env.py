#!/usr/bin/env python3
"""Create local ClearSight credentials once, without echoing secrets."""
import argparse
import os
from pathlib import Path
import secrets
from urllib.parse import quote


def write_environment(path, values):
    try:
        fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    except FileExistsError:
        print(f"Existing {path.name} kept. Credentials were not rotated.")
        return
    with os.fdopen(fd, "w", encoding="utf-8") as env_file:
        env_file.write("# Generated local credentials. Keep this file private.\n")
        for name, value in values.items():
            env_file.write(f"{name}='{value}'\n")
    print(f"Created private {path.name}.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--test", action="store_true", help="create isolated test credentials")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    password = secrets.token_urlsafe(32) + "@" + secrets.token_urlsafe(8)
    root_password = secrets.token_urlsafe(40)
    encoded = quote(password, safe="")
    if args.test:
        write_environment(root / ".env.test", {
            "TEST_DB_PASSWORD": password,
            "TEST_DB_ROOT_PASSWORD": root_password,
            "TEST_DB_PASSWORD_URLENCODED": encoded,
        })
        return

    host, port = "127.0.0.1", 3307
    database, username = "clearsight_dev", "clearsight_app"
    write_environment(root / ".env", {
        "APP_ENV": "development",
        "APP_HOST": host,
        "APP_PORT": 8080,
        "DB_HOST": host,
        "DB_PORT": port,
        "DB_DATABASE": database,
        "DB_USERNAME": username,
        "DB_PASSWORD": password,
        "DB_ROOT_PASSWORD": root_password,
        "DB_PASSWORD_URLENCODED": encoded,
        "DATABASE_URL": f"mysql://{username}:{encoded}@{host}:{port}/{database}",
    })


if __name__ == "__main__":
    main()
