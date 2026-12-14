---
id: tree-view
name: Tree View
category: Data Display
priority: 7
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/lipgloss/tree
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents: []
ux_role: Interactive hierarchical exploration with clean expand/collapse and keyboard traversal
---

# Tree View

## Purpose & UX Intent
Displays nested, hierarchical data (file trees, org structures, nested config keys, JSON/AST explorers) with clear branch guides, fast expand/collapse (`→`/`←`), and smooth scrolling—making deep hierarchies effortless to scan and navigate with keyboard or mouse.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss/tree` for static tree branch rendering (`├──`, `└──`, `│`) and `lipgloss` node styling.
- **Framework Layer Adds**:
  - **Interactive Cursor, Expansion State & Virtual Flattening**: `lipgloss/tree` is a static renderer; `Tree View` adds a flattened visible-node list keeping track of `Expanded` flags, cursor position, scroll offset, and lazy-loadable children.
  - **Ergonomic Tree Keybindings**: Standard `→` expands (or moves to first child if already expanded) and `←` collapses (or jumps to parent if collapsed/leaf), making deep navigation rapid.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Root`: `TreeNode{ ID, Label, Icon, Expandable, Expanded, Children, Disabled }`
  - `VisibleRows`: flattened slice of visible nodes `{ Node, Depth, IsLastSibling, AncestorMask }`
  - `Cursor`: `int`
  - `ScrollOffset`: `int`
  - `Width`, `Height`: `int`
- **Messages**:
  - `TreeNodeToggledMsg{ ID, NodeID, Expanded }`
  - `TreeNodeActivatedMsg{ ID, NodeID }` (on `Enter` or double-click)
  - `TreeSelectionChangedMsg{ ID, NodeID, AncestorPath }` (can sync `breadcrumb`!)

## Focus & Keybind Integration
- Registers with `focus-manager` (`CapturesText = false`).
- When focused:
  - `↑`/`k`, `↓`/`j`: move cursor through `VisibleRows`.
  - `→`/`l`: if collapsed & expandable → expand; if already expanded with children → move to first child.
  - `←`/`h`: if expanded → collapse; if collapsed or leaf → move cursor to parent node!
  - `space` / `enter`: toggle expand/collapse on branches, or emit `TreeNodeActivatedMsg` on leaves (configurable).
- Mouse: clicking disclosure glyph (`▾`/`▸`) toggles expansion; clicking row label selects/activates; wheel scrolls.

## Lip Gloss Styling & Layout Rules
- Guide lines (`│`, `├──`, `└──`) styled in `BorderSubtle` (`TextMuted` faint) so branch lines support hierarchy without overpowering node labels.
- Disclosure indicators: `▸` (collapsed), `▾` (expanded), `•` or file/folder icon (leaf).
- Active cursor row uses `focus-ring.SelectionStyle` (bright `Accent` when focused, muted `SurfaceSubtle` when unfocused).
- Long node labels truncate cleanly with `…` via `x/ansi.Truncate` to `Width`.

## Cross-Element Compatibility Notes
- **Breadcrumb (`breadcrumb`)**: `TreeSelectionChangedMsg.AncestorPath` feeds `Breadcrumb.SetPath` seamlessly in explorer layouts.
- **Focus Ring (`focus-ring`)**: Preserves clear selected-node visibility when focus moves to an adjacent inspector `box-panel`.
- **Split Pane (`split-pane`)**: Classic pairing: `Tree View` on left pane, `Markdown / Rich Text` or `Table / Data Grid` inspector on right pane.

## Edge Cases & Acceptance Criteria
1. **Deep nesting on narrow width**: Guide indentation caps or scrolls/truncates cleanly without panicking when depth × 2 exceeds `Width`.
2. **Collapsing parent while child selected**: Moves cursor safely to the collapsed parent node (never leaves `Cursor` out of bounds).
3. **Empty tree**: Renders calm `"Empty"` placeholder inside allocated height.
4. **Lazy-loaded branches**: Expanding an unloaded branch can show an inline loading indicator (`spinner`) while async `tea.Cmd` fetches children.
