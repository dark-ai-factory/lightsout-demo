# Intent (run 1): discount badge behind a switch

Draft for the run-1 issue. Travis approves the exact revision; edits after
approval require fresh approval.

## Idea

Shoppers should see at a glance that a product is discounted. Add a
`discount_badge` field to product responses, behind switch
`discount-badge`, default off.

## Public acceptance scenarios

1. Switch off: `GET /products/widget` returns exactly today's response —
   no `discount_badge` field. Same for `GET /products`.
2. Switch on: `GET /products/widget` (20% discount) includes
   `"discount_badge": "-20%"`.
3. Switch on: `GET /products/gadget` (no discount) has no
   `discount_badge` field, or it is empty — pick one in the spec and keep
   it consistent between list and single-product responses.
4. Switch on: `GET /products` badges every discounted product and no
   undiscounted one.
5. Unknown product still returns 404 in both switch states.

## Constraints

- One PR. Writable paths only (`catalog/**`, `cmd/**`, `flags/**`).
- Switch declared in `flags/flags.flagd.json`, default variant off.
- Existing tests stay green; add tests for the on-state.
- Commits carry `Signed-off-by` and `Assisted-by` trailers.
