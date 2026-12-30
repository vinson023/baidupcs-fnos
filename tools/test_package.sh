#!/bin/bash
# Only run inside a disposable container with --network none.
set -eu
mkdir -p /test/pkg /test/app /test/data
cd /test/pkg
tar xf "$1"
tar xzf app.tgz -C /test/app
export TRIM_APPDEST=/test/app wizard_run_user=www-data wizard_download_dir=/test/data
chown www-data /test/data
cmd/main install_callback
cmd/main start
cmd/main status
python3 /tests/test_package.py
cmd/main stop
test ! -S /test/app/app.sock
if cmd/main status; then exit 1; fi
