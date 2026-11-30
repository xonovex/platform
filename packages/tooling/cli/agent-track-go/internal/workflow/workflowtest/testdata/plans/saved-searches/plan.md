---
type: Workflow Plan
schema: workflow/plan/1
title: Saved searches
description: The Accounts service stores the saved searches of a signed-in customer.
generated: {by: revising-plan/0.1.1, at: 2026-10-28T09:04:49Z}
verified: {by: human:a.jansen, at: 2026-10-28T09:04:49Z}
status: stable
owners:
  - Search team
  - Accounts team
repositories:
  - name: web-shop
    resource: https://git.example.test/shop/web-shop.git
sources:
  - id: search-options
    resource: /research/saved-search-options-ovwb.md
    title: Saved search options
tags:
  - search
  - accounts
success_criteria:
  - id: s1
    text: "A request to save a search without a signed-in customer returns status 401 and stores nothing, checked by the Accounts service tests."
  - id: s2
    text: "The 21st saved search of one customer is rejected with status 409, checked by the Accounts service tests."
---

# Objective

A signed-in customer saves the product search they are looking at and gives it a name. The shop keeps the query and its filters, so the results are always current, and the Accounts service keeps up to 20 saved searches for each customer.

# Scope

In scope:

- Saving a named search for a signed-in customer, with a limit of 20 for each customer
- Listing the saved searches of a customer

Out of scope:

- Saved searches for guests
- Opening a saved search from the account menu, which the Search team plans as a later change
- A badge in the account menu with the number of saved searches, raised by the Search team for a later change

# Current state

The shop turns a search into one normalised string, and the account session names the signed-in customer or a guest.[^search-options] Nothing stores a search today.

# Success criteria

- A request to save a search without a signed-in customer returns status 401 and stores nothing, checked by the Accounts service tests.
- The 21st saved search of one customer is rejected with status 409, checked by the Accounts service tests.

<!-- generated:begin -->

## Decisions

- [Saved searches keep the query, not the results](/decisions/saved-searches-keep-the-query-not-the-results-opua.md)
- [The Accounts service stores saved searches](/decisions/the-accounts-service-stores-saved-searches-vbhx.md)

## Work

- [Saved searches for signed-in customers](/work/saved-searches-for-signed-in-customers-4kk7.md)
- [Store saved searches on the customer account](/work/store-saved-searches-on-the-customer-account-gc6s.md)

<!-- generated:end -->

[^search-options]: Saved search options, section Observed
