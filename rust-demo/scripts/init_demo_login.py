#!/usr/bin/env python3
"""Create a private password for the local database-backed demo account."""
from pathlib import Path
import argparse
import os
import secrets

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--apply-on-restart', action='store_true',
                    help='request a one-time migration and seed on local backend startup')
args = parser.parse_args()
path = Path(__file__).resolve().parents[1] / 'backend' / '.env.demo-login'
try:
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
except FileExistsError:
    print('Existing demo password kept.')
else:
    with os.fdopen(fd, 'w', encoding='utf-8') as file:
        file.write(secrets.token_urlsafe(24) + '\n')
    print('Created private backend/.env.demo-login for demo@clearsight.test.')


if args.apply_on_restart:
    try:
        marker = os.open(path.with_name('.env.demo-init'), os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    except FileExistsError:
        print('Demo initialization is already pending.')
    else:
        os.close(marker)
        print('Demo initialization requested for the next local backend start.')
