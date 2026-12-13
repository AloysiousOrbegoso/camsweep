// Moves focus to a screen's heading when it appears, so keyboard and screen
// reader users are not left on a control that no longer exists.
export function focusOnMount(node: HTMLElement) {
  node.focus()
}
