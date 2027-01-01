# ADR 0001: Self-contained HTML report

## Status
Accepted

## Context
The report loaded Tailwind CSS from a CDN when viewed. Reports are often opened as CI artifacts, offline or under a strict content security policy, where they rendered unstyled.

## Decision
The template embeds its own hand-written CSS and JavaScript. The report loads no external resource.

## Alternatives Considered
- Compile Tailwind CSS ahead of time and embed the output: keeps utility classes, but adds a build tool and a generated file to keep in sync.
- Keep the CDN: no maintenance, but does not solve the problem.

## Consequences
- The report renders anywhere, and the project needs no CSS toolchain.
- Styling changes are written by hand.
