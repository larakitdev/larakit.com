#!/bin/sh
# Runs pending migrations, then serves the site.
set -e
./app migrate --force
exec ./app
