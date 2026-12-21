# ManualAccounter
Recording one's accont manually.

## Data setup

Account history JSON files are kept in a separate private repository and are not
committed to this one. The repository URL is set locally in `.env`
(git-ignored). Tasks are run with [Task](https://taskfile.dev/).

1. Create the config file and set the URL of your data repository.

   ```sh
   cp .env.example .env
   # edit .env
   # DATA_REPO_URL=<URL of your private data repository>
   # DATA_DIR=data
   ```

2. Clone the data repository into `DATA_DIR` (default: `data/`).

   ```sh
   task data:clone
   ```

3. Build and run with a local account file.

   ```sh
   task build
   mkdir -p charts
   ./main -a data/<account>.json <valuation> <gain>   # append an entry
   ./main -a data/<account>.json                      # draw the chart only
   ```

   Charts are written to `charts/` (git-ignored). The directory must exist
   beforehand.

### Recording all accounts interactively

```sh
task input   # or: ./main input -data data
```

For every `*.json` account in the data directory, the last entry is shown and
the current valuation and gain are asked (`1,234,567` style is accepted; leave
the valuation empty to skip the account). After a confirmation, the new entries
are appended with the current time.

### Viewing charts in a browser

```sh
task serve         # via portless: https://manualaccounter.localhost
task serve:plain   # or: ./main serve -addr 127.0.0.1:8080 -data data
```

`task serve` runs the server through [portless](https://github.com/vercel-labs/portless)
(`npm install -g portless`), so open https://manualaccounter.localhost/. Without
portless, use `task serve:plain` and open http://127.0.0.1:8080/. The top page shows every `*.json` account in the
data directory together with their daily total; `/account/<name>` shows one
account. The JSON files are read on every request, so reload the page to see new
entries. The server listens on localhost only by default; do not expose it
publicly.

### Syncing data

```sh
task data:pull  # fetch the latest data
task data:push  # commit (dated message) and push the data changes
```

Run `task data:push` after updating the data; otherwise changes stay only on the
local machine.
