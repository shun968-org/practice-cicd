#!/usr/bin/env bash

set -ex

cd src/

mysql -u root --password=password --default-character-set=utf8mb4 -e "source migration/20250131_create_db.sql"
sql_files=$(find migration/ -name '*.sql' -not -path "migration/20250131_create_db.sql" | sort)
for sql in ${sql_files}; do
	mysql -u root --password=password --default-character-set=utf8mb4 -e "source ${sql}"
done
