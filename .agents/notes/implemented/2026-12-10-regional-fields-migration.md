# Regional fields when upgrading to 0.0.1

Status: implemented

## Problem

The regional API and the December control contract expose different template filters, image settings and subscription fields. A caller could copy a working preview option into the destination SDK and lose its intended effect.

## Decision

Describe each affected input or return on the corresponding row of the destination migration guide. Point readers to the table for their language. Store future execution logs outside the repository or in CI.

## API design

The destination uses its December control contract. The template prefix, legacy subscription plans, copy settings and regional-only result fields have no implicit translation to that contract.

## Alternatives considered

Mapping a regional subscription plan to a QoS value would introduce a service guarantee absent from the two published contracts.

## Dependencies

The regional Sandbox 2026-08-20 catalog and the supplied 2026-12-15 OpenAPI define the two interfaces.

## Test strategy

Compare each affected method with the generated source for both branches and check links and table rendering.

## Acceptance criteria

Callers can identify changes to their typed inputs and results from each method's row. Historical run records remain available through Git history.
