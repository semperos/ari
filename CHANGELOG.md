# vnext

- New `rng` extension: an R-compatible random number generator (R's default Mersenne-Twister with Inversion normals). `rng.seed`, `rng.rnorm`, `rng.runif`, `rng.qnorm`, `rng.state` give draws bit-for-bit identical to R's `set.seed`, `rnorm`, `runif`, `qnorm`, `.Random.seed`, verified against R 4.6.2.
- Breaking: statistics moved from `libs/math.goal` to `libs/stats.goal`, which now holds `avg`, `avgs`, `msum`, `mavg`, `med`, `cile`, `qpi`, `demean`, `var`, `svar`, `dev`, `sdev`, `cov`, `scov`, `cor` and `summary`; `math` keeps `pi`, `gcd`, `lcm` and `cmb`. Use `stats.avg` where you used `math.avg`. `stats` no longer imports `math` from the binary's embedded copy of the libraries.
- The `stats` verbs follow q: `var`, `dev` and `cov` divide by n; new `svar`, `sdev` and `scov` divide by n-1 (like R's `var`, `sd` and `cov`). `avg`, the variance family and `cile` ignore nulls (pairwise for `cov`/`scov`/`cor`), and empty and single-item lists give the same results as q. They use centered sums with a second pass to refine the mean, instead of `avg[x*x]-avg[x]^2`, which lost precision for data with large means and could return a negative variance. New `stats.demean` returns deviations from the mean. `stats.cor` is clamped to [-1,1]. `tests/stats-test.goal` checks these against results from q (`tests/testdata/stats-q.q`).
- Breaking: `stats.cile` now interpolates like R's default `quantile` (type 7), so `cile[0.5;x]` equals `med x`, and it accepts a list of probabilities. Before, it returned the nearest lower order statistic without interpolating. Checked against R (`tests/testdata/cile-r.R`).
- Breaking: `stats.summary` ignores nulls, and its `sd` is now the sample standard deviation (`sdev`), as in R and pandas.

# v0.5.1 2026-10-21

- Security: built with Go 1.26.10, which distrusts the compromised eMudhra intermediate CA certificates in `crypto/x509` ([GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809), CVE-2026-111943). This affects TLS verification for the HTTP client. Upgraded `golang.org/x/net` to v0.61.0.
- Upgraded to [Goal 1.8.1](https://codeberg.org/anaseto/goal/src/branch/master/CHANGES.md).
- New `plot` library (`libs import"plot"`) for basic plots, in the terminal via the kitty graphics protocol and as PNGs. Translated from [`plot.k`](https://codeberg.org/zoomlogo/kp/src/branch/main/plot.k).
- Dependency bumps: DuckDB driver v2.10506.0, modernc.org/sqlite v1.60.1.

# v0.5.0 2026-09-24

- Upgrade DuckDB driver to official github.com/duckdb/duckdb-go/v2 module, version v2.5.0.

# v0.4.0 2026-09-09

- Upgrade to [Goal 1.8.0](https://codeberg.org/anaseto/goal/src/branch/master/CHANGES.md?trans-rights=human-rights#v1-8-0-2026-09-01)
- Increased coverage of resty client options for HTTP client and request functions.
- In the repo, see labs and scripts/run-lab for a J-inspired lab system and some example labs.

# v0.3.0 2026-06-04

- Upgrade to [Goal 1.6.0](https://codeberg.org/anaseto/goal/src/commit/108ca158bcc18ef9265e786951ffce7021884089/CHANGES.md#v1-6-0-2026-05-04).
- Leveraging Goal's new `HelpFunc` for fuller help documentation on its own extensions.
- GUI features (Fyne) removed. Since introducing them, I didn't use them or find them effective for my needs. The REPL has remained sufficient.
- DuckDB support re-added. I use the CSV and JSON automatic recognition of DuckDB quite a bit for initial data import.

# v0.2.1 2026-05-02

Rewrite of ari. Used pi agent + Claude Sonnet 4.6 to help me.

- Uses Goal's supported CLI harness. Cobra and Viper dependencies removed.
- Removes DuckDB dependency (will probably add back later given how versatile DuckDB itself is); includes SQLite at this point (smaller footprint)
- Adds Fyne GUI library as a dependency
- Ports some of ari's definitions, but not all
- More comprehensive http client implementation (still built on go-resty)

See https://github.com/semperos/ari/pull/92 for full changeset.

# v0.2.0

This build did not release successfully. See the v0.2.1 section above.

# v0.1.5 2026-04-06

- Upgrade to Goal 1.5.0
- Addition of `helps` function, which returns help as a string instead of printing it.
- Upgrades Go version to 1.24, including relevant tweaks to WASM build.
- Imports the full suite of Goal extensions (see Goal's full.go).
- Adds Goal's new flag lib.
- Many Ari functions were written with scalar use-cases in mind, but many of them would be more powerful if they supported both scalar and array arguments. Such pervasive/broadcasting behavior has been added to the following functions:
  - `time.format` _(also swapped arg order)_
  - `time.parse`
- Removes TUI-related functionality and underlying Go dependencies
- Removes the rich REPL (line editing, history, auto-complete), since in practice I do not use it and the UX had bugs. I use the `ac` function for auto-complete.

# v0.1.4 2024-10-14

- Corrects the version of itself that Ari reports to Goal, surfaced via `rt.get"v"`
- (Dev) Adds `./scripts/release` (written in Goal) to better automate releases of Ari

# v0.1.3 2024-10-11

- Latest Goal version integrated, including latest `lib/*.goal` files and help content. I neglected to upgrade to the latest before cutting v0.1.2.
- Removed `rtnames` because Goal's `rt.get` now has everything needed for `ac`. This change removed adding verbs to the auto-complete, because except for `::` they're all single characters and thus not something people would be trying to auto-complete on.

# v0.1.2 2024-10-11

- Removed Ari's `glob` and `abspath` now that Goal has them.
- Made `help` use Goal's updated help, while also adding a dyadic arity that allows adding/overriding help entries in Goal code.
- Added `rtnames` which is a dictionary, the values of which are all globals, keywords, and syntax characters defined in the Goal environment
- Added `ac` function (mnemonic "auto-complete") which relies on `rtnames` to match names based on glob (if arg is string) or regex (if arg is regex).
- `pp.tbl` and `pp.dict` which invoke `fmt.tbl` and `fmt.dict` with default values (all rows/columns; `"%.2f"` float format)
- `time.utc` to set location of a time value to UTC
- `time.format` to format a time with a given format. Format constants from Go's `time` package are already defined.
- `time.date` to create a time object given the year, month, day, hour, minute, second, nanosecond, and location. Accepts 1 to 8 arguments, defaulting to 0 values and UTC for those omitted.
- `time.*` functions to extract parts of a time object
- `time.loadlocation` to create a location object given a canonical IANA name (and given the system has IANA data)
- `time.fixedzone` to create an ad hoc location object given a name and offset-in-seconds-from-UTC
- `time.locationstring` to get a string representation of a location object
- `url.encode` monad to escape either a path (if arg is string) or query parameters (if arg is dictionary)
- `http.serve` dyad to run an HTTP server. See implementation for details.
- Bug Fix: Raw REPL would not properly ignore comment content. Fix ported from anaseto's fix in the Goal repo [here](https://codeberg.org/anaseto/goal/commit/ec3e8a97179fd6ff8bfe035504cf0a9b506312c).
- Upgrades to go-resty and go-duckdb dependencies.

# v0.1.1 2024-09-13

- Goal version from commit [fa948e4ad6cb7c9d5d8d1b0d6b95e5128d600087](https://codeberg.org/anaseto/goal/commit/fa948e4ad6cb7c9d5d8d1b0d6b95e5128d600087)
- Test framework. See usage in the `testing/` folder and the test scripts in the `scripts/` folder.
- Raw REPL. The default REPL provides a rich editing experience with history, auto-complete, etc.
  However, that rich REPL is not ideal for evaluating code that is sent from an editor to the REPL,
  since it is both slow and doesn't allow for more than one complete multi-line expression at a time.
  Running with `ari -r` provides a much simpler REPL similar to Goal's which is more performant and
  allows for an arbitrary amount of input.
- Output format supported in Goal and SQL modes. See `ari --help` or `)output.` at the REPL for options.
  Initial output formats supported are CSV/TSV, Markdown, LaTeX, and JSON (both compact and indented).
- `glob` and `abspath` functions, which wrap Go's `path/filepath.Glob` and `path/filepath.Abs`
  functions respectively.
- `FILE` is bound to the absolute path to the current source file when invoking `ari` for one-off execution of a script.
  TBD whether this will remain absolute path or be changed to relative.
- `csv.tbl` and `json.tbl` functions for creating Goal tables from output of `csv` and `json` respectively.
  JSON payload is expected to be a JSON array of JSON objects with common keys.
- `tui.style`, `tui.color`, and `tui.render` functions for creating colorized/stylized output at the terminal.

# v0.1.0 2024-08-26

- Initial release
- Goal language with HTTP, SQL, and nascent date/time extensions.
- Custom CLI with auto-completion and feature-rich line editing with bubbline library.
- Starting to use ari for load-bearing scripting and data analysis, so it's time to cut an initial release.
