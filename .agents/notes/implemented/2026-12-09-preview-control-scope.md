# Preview control resources

Status: implemented

## Problem

The preview client exposed TemplateCache and WarmPool. Both resources were removed from the requested product scope. [Scope request](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/10)

## Decision

Remove both resource handles, the four template cache operations and the five warm pool operations. Preview exposes 37 control operations across Sandbox, Template, Team, APIKey, Quota, Volume and Snapshot.

## Public contract

Go drops the exported client fields, services, request and result types, and both list pagination methods. The remaining control parameters and results, including template CPU and memory selection, retain their meanings.

## Alternatives considered

A deprecated alias or a method that always fails would still expose the removed operations to callers and code completion.

## Dependencies

Keep the pinned service definitions as source material. The preview generators select the supported controls and emit only their reachable models. The corresponding Python change is tracked in [the other SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/86).

## Verification

Check the packaged public surface, the retained control contracts, generated code and the current examples. [Executed checks](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/blob/e48abe8ce418b9c7360beee68dea7f33d1ab6acb/.agents/evidence/verify/2026-12-09-preview-control-scope.md)

## Acceptance criteria

The two resource handles and their dedicated types, methods and pagination helpers are absent. The seven retained resources remain usable. The preview reference and multi-size design describe only the supported operations.
