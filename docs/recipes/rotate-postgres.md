# Rotate a Postgres password

Postgres reads `POSTGRES_PASSWORD` only when it creates its data folder. After that, the password lives in the database,
so changing `db.env` alone locks your services out. You have to change both.

This uses the [docker compose setup](docker-compose.md), where the key is marked `rotatable=service`.

1. **Check** that the files agree now:

   ```sh
   envcharter check
   ```

2. **Rotate the files.** `db.env` and every connection string change together:

   ```console
   $ envcharter rotate db.env:POSTGRES_PASSWORD --files-only
   db.env POSTGRES_PASSWORD: rotated
   api.env DATABASE_URL: updated
   worker.env DATABASE_URL: updated
   now set the new value in the service that stores it
   ```

3. **Set the new password in Postgres.** Open `db.env` to copy it, then paste it when `psql` asks:

   ```sh
   docker compose exec db psql -U shop -d shop -c '\password shop'
   ```

   `\password` encrypts the password before it sends it, so it does not end up in the server's log. No old password is
   needed: the official image trusts connections from inside the container.

4. **Restart what uses it:**

   ```sh
   docker compose up -d
   ```

   docker compose creates the containers again whose env files changed. That includes the database, so expect a short
   interruption.

Between steps 3 and 4, open connections go on working, but new ones with the old password fail. Do the two right after
each other.

## If something goes wrong

The files are the truth: whatever `db.env` says now is what you set in step 3. If step 3 failed, fix the cause and
repeat it. The files do not need to change again.
