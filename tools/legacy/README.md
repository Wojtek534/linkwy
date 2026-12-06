# Export a legacy Linkwy library

Build on a Mac or Linux machine with Go and run the checks from this folder.

    make check
    make build

On the droplet, run `uname -m`. Copy the amd64 binary for x86_64 or the arm64 binary for aarch64 to the droplet as `legacy-export`. Enter the database password in an owner-only PostgreSQL password file (mode 0600). Use the managed database URL without its password and require TLS.

    ./legacy-export 'postgres://reader@host/database?sslmode=verify-full' --user 'reader@example.test' --out library.zip

The exporter uses one read-only, repeatable-read transaction with a five-minute deadline. It sends parameters separately and rolls the transaction back. It publishes the validated archive under a new name. The table counts the records written and explains omissions. Legacy trust checks, snapshot metadata and mode flags stay behind. Only the account number is used from the account record.

Copy the archive to a private Mac folder. Build the desktop app with `make desktop` from the app folder, import into its own data folder, then compare the counts to the exporter and the hosted library. Set the backup folder, press **Back up now**, and remove the archive from the droplet. Keep the trial library until the final move.

The source tests create and remove a private schema when `LEGACY_TEST_DATABASE_URL` points to a disposable local PostgreSQL 17 instance. Without that variable they skip.
