<div style="text-align: center;">
  <img src=".repo/icon.png" alt="Repository icon" width="120">
</div>

# md2quill

A bridge between Markdown and Minecraft Book and Quills.<br>

Intended usage (may change):

```
Convert Markdown files into Minecraft Book & Quill JSON.

Usage:
  md2quill <input.md> [flags]

Examples:
  md2quill example.md                Convert example.md into a Minecraft compatible JSON file.
  md2quill example.md -f give -c     Convert example.md to a Minecraft give command.

Flags:
  -o, --output string   Output file path (use '-' for stdout)
  -f, --format string   Output format: json, give, loot (default "json")
  -t, --title string    Override book title
  -a, --author string   Override book author
  -c, --copy            Copy output directly to clipboard
  -v, --version         Print version information
  -h, --help            Help for md2quill
```