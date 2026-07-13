# VelaFetch

> Paste a link and bring the video home. 粘贴链接，将视频带回本地。

VelaFetch is a focused desktop video downloader for macOS. Paste or drag a video URL into the window and VelaFetch detects the source, resolves a useful title, and keeps the download queue local.

VelaFetch 是一款专注于 macOS 的极简视频下载工具。粘贴或拖入视频链接后，它会自动识别来源、获取可读标题，并在本地管理下载队列。

## Highlights

- Paste, global `⌘V`, drag-and-drop, and clipboard suggestions.
- Automatic routing for Bilibili, HLS/M3U8, direct media, and yt-dlp-supported sites.
- Real page titles, visible failures, detailed logs, and one-click file access.
- Native macOS vibrancy, compact controls, and light/dark appearance.
- No analytics or Sentry telemetry is enabled in this edition.

## Build from source

Requirements: Node.js 20+, pnpm 10+, and Go 1.25+.

```bash
pnpm install
pnpm deps:download
pnpm dev:electron
```

Create a macOS installer with:

```bash
pnpm release:electron
```

Downloaded media may be subject to copyright and platform terms. Use VelaFetch only for content you are authorized to save.

## Architecture

The desktop app uses Electron, React 19, Tailwind CSS 4, and Ant Design 6. A Go service backed by Gin and SQLite coordinates downloads through yt-dlp, BBDown, N_m3u8DL-RE, and ffmpeg.

## Project lineage

VelaFetch is an independent edition derived from [realruian/catch](https://github.com/realruian/catch), which itself is based on [caorushizi/mediago](https://github.com/caorushizi/mediago). It is not presented as wholly original work. The new edition adds a distinct identity, corrects configuration and repository metadata, refreshes packaging assets, and keeps the focused desktop workflow.

### Compatibility notes

The serialized downloader type `mediago`, upstream `mediago-core` / `mediago-player` artifact names, and the `mediago` ClawHub command remain intentionally unchanged. They are compatibility identifiers used to interoperate with the inherited API and upstream binary releases; they are not the VelaFetch product name.

## License

MIT. Required upstream copyright and permission notices are preserved in [LICENSE](./LICENSE).
