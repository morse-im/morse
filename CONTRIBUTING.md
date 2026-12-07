# Contributing

Thanks for helping make MORSE usable. Accessibility is the point of the project, so it is also
the main review criterion.

## Before you start

- Read [ARCHITECTURE.md](docs/ARCHITECTURE.md) and [ACCESSIBILITY.md](docs/ACCESSIBILITY.md).
- For a large change, open an issue first so the design can be discussed.
- Do not add a framework, SPA, CSS framework, icon font or accessibility overlay without an
  explicit design discussion.

## What makes a good change

- The keyboard path is complete and obvious.
- The screen reader output is meaningful, not just technically present.
- Focus is preserved or moved deliberately.
- Errors and status changes are announced.
- Nothing depends on color, hover or pointer input.
- The change is small enough to review.

## Attribution

MORSE's feature research builds on Telegram Desktop, AyuGram Desktop and SleepyGram. If you adapt
code or text from another project, keep its copyright header, add the source link and update
[NOTICE.md](NOTICE.md). Do not remove attribution to make a change look original.

## Testing

Before opening a pull request, run the checks that exist at that point (the project is
pre-alpha; this section will grow with the codebase). Interface changes should be exercised with
a real screen reader:

- NVDA with Edge on Windows;
- Narrator with Edge on Windows;
- Prism for read-aloud changes.

State the environment in the pull request. If you could not test with a screen reader, say so
explicitly.

## Pull requests

- Keep one concern per pull request.
- Describe the user-visible behavior, not only the implementation.
- Include the accessibility impact and how it was verified.
- Update documentation when a decision changes.
- Do not commit secrets, `api_id`/`api_hash`, session databases or logs containing message text.

## Commit messages

Use the format from AGENTS.md: `type(scope): summary`, then a body with `Why:`, `What:` and
`Proof:`. Explain *why* in the body when the reason is not obvious.

## Reporting bugs

Use the issue templates. For a bug, include:

- Windows version and screen reader version;
- browser or shell version;
- whether the problem reproduces with the keyboard only;
- what was announced versus what should have been announced.

## Code of conduct

Be respectful and specific. Discrimination, harassment and dismissive comments about disabled
people are not welcome. Maintainers may remove comments or contributions that violate this
principle.

## License

By contributing, you agree that your contribution is licensed under GPL-3.0, the license of this
repository.
