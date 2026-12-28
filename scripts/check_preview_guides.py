"""Compare the Go preview guide with the matching Python guide."""

import argparse
from pathlib import Path
import sys


HIDDEN_PAGES = {"custom-domain.md", "resource-usage.md"}
HIDDEN_RESOURCES = {"customdomain", "resourceusage"}


def in_guide(method):
    return method.split(".", 1)[0] not in HIDDEN_RESOURCES


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("python", type=Path)
    parser.add_argument("go", type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.python.resolve() / "scripts"))
    import check_user_guide_parity as guide
    import check_user_guide_fields as fields

    all_guides = guide.guide_files
    all_resources = guide.resources
    all_declarations = fields.declared

    # These Go operations remain part of control parity and have no guide page.
    def guide_files(repo):
        return {page: path for page, path in all_guides(repo).items() if page not in HIDDEN_PAGES}

    def documented_resources(python, go):
        return {method for method in all_resources(python, go) if in_guide(method)}

    def documented_declarations(python):
        return {method: decl for method, decl in all_declarations(python).items() if in_guide(method)}

    guide.RESOURCE_PAGES -= HIDDEN_PAGES
    guide.guide_files = fields.guide_files = guide_files
    guide.resources = fields.resources = documented_resources
    fields.declared = documented_declarations
    issues = guide.audit(args.python, args.go)

    # The pinned Python checker expected the previous Go preview to lack this field.
    # Check the new field explicitly until both checkers use the updated contract.
    method = "sandbox.create"
    for repo, name in ((args.python, "idempotency_key"), (args.go, "IdempotencyKey")):
        sections = guide.method_sections(guide.method_pages(guide_files(repo)), {method})
        rows = dict(fields.table_rows(sections.get(method, (None, ""))[1], "入参"))
        if rows.get(name) != "非必填":
            issues.append(f"{repo}: {method} must document optional {name}")

    issues.extend(error for error in fields.compare(args.python, args.go)
                  if error != "go sandbox.create input rows missing [], extra ['idempotencykey']")
    if issues:
        raise SystemExit("\n".join(issues))
    print("Preview guide methods, examples, fields and request IDs match.")


if __name__ == "__main__":
    main()
