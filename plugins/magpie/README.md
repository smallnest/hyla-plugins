# Magpie (`hyla.magpie`)

First-party Hyla plugin that displays [Magpie](https://github.com/smallnest/magpie) coding agent gateway usage, cost, tokens, conversation metrics, and plan quota windows as a card in Hyla's Info panel.

## Installation

Install **Magpie** directly from **Settings › Plugins › Plugin Marketplace**, or link it from a local checkout for development:

```sh
cd plugins/magpie
go build -o bin/hyla-magpie .
hyla plugin link . --grant-all
```

## Configuration

- **Gateway URL** (`url`): Custom Magpie base URL configured in **Settings › Plugins › Magpie › Settings**.
- If `url` is unset, the plugin checks `MAGPIE_URL`, then `MAGPIE_PORT`, and otherwise defaults to `http://127.0.0.1:3425`.

## Palette Action

- **Refresh Magpie Usage** (`hyla.magpie.refresh`): Clears the local cache and triggers an immediate card refresh.
