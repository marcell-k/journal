# journal

A little TUI for running your daily focus blocks. Tracks sleep and
feel too, and keeps a weekly goal list. Everything lives in a local SQLite
file (`journal.db`).

## Build

```bash
go build -o journal .
```

## Configuration

Settings are read from `<user config dir>/journal/config.json` (on macOS)

```json
{
  "timezone": "Europe/Berlin",
  "db_path": "./journal.db",
  "notes_dir": "notes",
  "editor": "nvim"
}
```
The database schema is created automatically on open; changing the timezone
later does not rewrite historical blocks.

## The easy way: `./journal tui`

Run `journal tui` and you get a full dashboard — blocks, goals, sleep,
projects, notes, and metrics, all in one screen. Tab between sections,
`n` to create, `u` to update, `d` to delete, `enter` to view detail. Press
`enter` on the Notes tab to open a project's notes in nvim, or `ctrl+e` in any
form to edit the focused note field in nvim.

If you'd rather script things or run from a habit-tracking cronjob, every
piece is also its own CLI command:

### Blocks
![Block](assets/block.png)

### Sleep / daily check-in
![Sleep](assets/wellnes.png)
`./journal sleep log [--hours] [--quality] [--feel] [--water] [--day] [--notes]` —

### Weekly goals
![Goals](assets/goals.png)
`./journal goal add/list/done/edit/delete` — a simple weekly goal list, numbered
so you can reference them quickly (`journal goal done 2`).

### Projects
`./journal project add/list/rename/delete` — projects are just names blocks get
tagged with. Can't delete one that has blocks logged against it.

### Metrics
![Metrics](assets/metrics.png)


## License

See [LICENSE](LICENSE).
