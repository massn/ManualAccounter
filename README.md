# ManualAccounter
Recording one's accont manually.

## Data setup

Account history JSON files are kept in a separate private repository and are not
committed to this one. The repository URL is set locally in `config.mk`
(git-ignored).

1. Create the config file and set the URL of your data repository.

   ```sh
   cp config.mk.example config.mk
   # edit config.mk
   # DATA_REPO_URL = <URL of your private data repository>
   # DATA_DIR = data
   ```

2. Clone the data repository into `DATA_DIR` (default: `data/`).

   ```sh
   make data-clone
   ```

3. Build and run with a local account file.

   ```sh
   make build
   mkdir -p charts
   ./main -a data/<account>.json <valuation> <gain>   # append an entry
   ./main -a data/<account>.json                      # draw the chart only
   ```

   Charts are written to `charts/` (git-ignored). The directory must exist
   beforehand.

### Syncing data

```sh
make data-pull   # fetch the latest data
make data-push   # commit (dated message) and push the data changes
```

Run `make data-push` after updating the data; otherwise changes stay only on the
local machine.
