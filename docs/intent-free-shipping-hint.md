# Intent (run 2): free-shipping hint behind a switch

Demo 0 run 2. Travis approves the exact revision; edits after approval
require fresh approval. Product IDs in the catalog: widget, gadget, gizmo,
doohick.

## Idea

Shoppers should see when a product ships free. Add a `free_shipping` boolean
field to product responses, behind switch `free-shipping-hint`, default off.
A product ships free when its price is at least 5000 cents.

## Public acceptance scenarios

1. Switch off: `GET /products/widget` and `GET /products` return exactly
   today's responses (including `discount_badge` behavior from run 1) — no
   `free_shipping` field anywhere.
2. Switch on: `GET /products/doohick` (12345 cents) includes
   `"free_shipping": true`.
3. Switch on: `GET /products/widget` (1999 cents) has no `free_shipping`
   field, or it is false — pick one in the spec, consistent list vs single.
4. Switch on: `GET /products` marks every product at or above 5000 cents and
   no product below it. (gadget is 4999 — just below.)
5. Unknown product still returns 404 in both switch states.
6. The run-1 `discount-badge` switch behavior is unchanged in all four
   combinations of the two switches.

## Constraints

- One PR. Writable paths only (`catalog/**`, `cmd/**`, `flags/**`).
- Switch declared in `flags/flags.flagd.json`, default variant off.
- Existing tests stay green; add tests for the on-state.
- Commits carry `Signed-off-by` and `Assisted-by` trailers.
