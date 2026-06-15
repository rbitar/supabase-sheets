# Sheets for Supabase

Explore and edit your Supabase tables in the terminal.

<br />
<p align="center">
<img width="800" src="./examples/demo.gif?raw=true" alt="Sheets for Supabase" />
</p>
<br />

## Features

* Browse and edit any Supabase table without leaving the terminal
* Vim-style navigation and editing keybindings
* Save changes back to Supabase with `:w`
* Full undo/redo, search, marks, and jump list

## Setup

Create a `.env` file in the project directory (or export the variables):

```
SUPABASE_PROJECT_REF=your_project_ref
SUPABASE_SERVICE_ROLE_KEY=your_service_role_key
```

Then launch:

```bash
sheets
```

You'll see a table picker. Select a table to browse and edit its data.

## Navigation

* <kbd>h</kbd>, <kbd>j</kbd>, <kbd>k</kbd>, <kbd>l</kbd>: Move the active cell
* <kbd>gg</kbd>, <kbd>G</kbd>, <kbd>5G</kbd>, <kbd>gB9</kbd>: Jump to the top, bottom, a row number, or a specific cell
* <kbd>0</kbd>, <kbd>^</kbd>, <kbd>$</kbd>: Jump to the first column, first non-empty column, or last non-empty column in the row
* <kbd>H</kbd>, <kbd>M</kbd>, <kbd>L</kbd>: Jump to the top, middle, or bottom visible row
* <kbd>ctrl+u</kbd>, <kbd>ctrl+d</kbd>: Move half a page up or down
* <kbd>zt</kbd>, <kbd>zz</kbd>, <kbd>zb</kbd>: Align the current row to the top, middle, or bottom of the window
* <kbd>/</kbd>, <kbd>?</kbd>: Search forward or backward
* <kbd>n</kbd>, <kbd>N</kbd>: Repeat the last search
* <kbd>ma</kbd>, <kbd>'a</kbd>: Set a mark and jump back to it later
* <kbd>ctrl+o</kbd>, <kbd>ctrl+i</kbd>: Move backward or forward through the jump list
* <kbd>q</kbd>, <kbd>ctrl+c</kbd>: Quit

## Editing

* <kbd>Enter</kbd> or <kbd>i</kbd>: Edit the current cell
* <kbd>Enter</kbd> or <kbd>ESC</kbd>: Save cell and return to navigation
* <kbd>Alt+Enter</kbd>: Insert a newline within a cell
* <kbd>I</kbd>: Edit from the start of the cell
* <kbd>c</kbd>: Clear the cell and start editing
* <kbd>o</kbd>, <kbd>O</kbd>: Insert a row below or above and start editing
* <kbd>Tab</kbd>, <kbd>Shift+Tab</kbd>: In insert mode, commit and move right or left
* <kbd>v</kbd>, <kbd>V</kbd>: Start a visual selection or row selection
* <kbd>y</kbd>, <kbd>yy</kbd>: Copy the current cell, or yank the current row(s)
* <kbd>x</kbd>, <kbd>p</kbd>: Cut the current cell or selection, and paste
* <kbd>dd</kbd>: Delete the current row
* <kbd>u</kbd>, <kbd>ctrl+r</kbd>, <kbd>U</kbd>: Undo and redo
* <kbd>.</kbd>: Repeat the last change

## Command Mode

Press <kbd>:</kbd> to open the command prompt:

- <kbd>:w</kbd> save changes to Supabase
- <kbd>:wq</kbd> or <kbd>:x</kbd> save and quit
- <kbd>:q</kbd> quit
- <kbd>:tables</kbd> go back to the table picker
- <kbd>:reload</kbd> or <kbd>:r</kbd> reload the current table from Supabase
- <kbd>:goto B9</kbd> or <kbd>:B9</kbd> jump to a cell
- <kbd>:help</kbd> or <kbd>:?</kbd> show available commands

## Installation

Install with Go:

```sh
go install github.com/maaslalani/sheets@main
```

## Credits

Built on top of [Sheets](https://github.com/maaslalani/sheets) by [Maas Lalani](https://github.com/maaslalani), a terminal spreadsheet application. The original vim-style navigation, editing, and TUI rendering come from that project.

Maintained by [Frontend AI, Inc.](https://www.frontend.co)

## License

[MIT](https://github.com/maaslalani/sheets/blob/master/LICENSE)
