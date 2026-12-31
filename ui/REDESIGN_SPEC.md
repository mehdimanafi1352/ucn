# UCN Interface Redesign

This branch is reserved for the new UCN graphical interface based on the four user-provided visual references.

## Design direction

- Dark-first, responsive dashboard with restrained surfaces, rounded panels, clear typography, and a compact navigation rail.
- Four primary workspaces:
  1. Network overview and node status.
  2. Blockchain explorer (blocks, transactions, addresses, and network statistics).
  3. Wallet (assets, transaction history, send, and receive).
  4. AI compute marketplace (providers, offers, and rentals).
- User customization: light/dark/system theme, accent color, font scale, compact/comfortable density, sidebar collapse, language, dashboard card visibility/order, refresh interval, and reset-to-default.
- Keep the existing UI and node implementation intact until the redesign is reviewed and accepted.

## Integration constraints

- Use the existing UCN node API; do not display fabricated chain, wallet, mining, or marketplace data as live data.
- The current confirmed node status endpoints are `/health` and `/peers`.
- Existing UI API calls for blocks, transactions, addresses, wallet, mining, and marketplace-related features must be verified against the actual node handlers before being presented as operational.
- Features without a real backend endpoint must be clearly marked unavailable or left as non-interactive design placeholders.
- Keep node consensus, genesis parameters, storage, and mining behavior out of scope for this UI-only branch.

## Acceptance checks

- React production build succeeds.
- Every visible control has a working action or is explicitly disabled with a reason.
- Desktop and mobile layouts are usable.
- Theme and customization preferences persist locally and can be reset.
- Network status is sourced from the connected UCN node.
- No changes are merged into the default branch until the user approves the tested result.
