# Intent (run 3): gift-wrap option behind a switch

Demo 0 run 3. Travis approves the exact revision; edits after approval
require fresh approval. Product IDs in the catalog: widget, gadget, gizmo,
doohick.

## Idea

Shoppers should see that gift wrapping is available and what it costs. Add a
`gift_wrap_cents` integer field to product responses, behind switch
`gift-wrap-option`, default off. Gift wrap costs 499 cents for every product.

## Public acceptance scenarios

1. Switch off: `GET /products/widget` and `GET /products` return exactly
   today's responses (including `discount_badge` and `free_shipping`
   behavior) — no `gift_wrap_cents` field anywhere.
2. Switch on: `GET /products/widget` includes `"gift_wrap_cents": 499`.
3. Switch on: `GET /products` includes `"gift_wrap_cents": 499` on every
   product.
4. Unknown product still returns 404 in both switch states.
5. The run-1 `discount-badge` and run-2 `free-shipping-hint` switch
   behaviors are unchanged in all eight combinations of the three switches.

## Constraints

- One PR. Writable paths only (`catalog/**`, `cmd/**`, `flags/**`).
- Switch declared in `flags/flags.flagd.json`, default variant off.
- Existing tests stay green; add tests for the on-state.
- Commits carry `Signed-off-by` and `Assisted-by` trailers in one trailer
  paragraph (no blank line between them).
