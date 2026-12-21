"""Copy selected standalone Eta skills into an existing frontend project."""
from pathlib import Path
import argparse
import shutil

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tool", choices=["codex", "claude", "both"])
    parser.add_argument("project", type=Path, help="Existing frontend root")
    parser.add_argument("skills", nargs="+", help="eta-template etc. or all")
    args = parser.parse_args()
    project = args.project.expanduser().resolve()
    if not project.is_dir():
        parser.error("Project directory does not exist")
    available = {p.parent.name: p.parent for p in Path(__file__).resolve().parent.glob("eta-*/SKILL.md")}
    names = sorted(available) if args.skills == ["all"] else sorted(set(args.skills))
    if not names or not set(names).issubset(available):
        parser.error("Choose all or names from " + ", ".join(sorted(available)))
    consumers = {"eta-data", "eta-template", "eta-user", "eta-dict", "eta-dept",
                 "eta-role", "eta-app", "eta-authorize", "eta-setting", "eta-stats"}
    if consumers.intersection(names) and "eta-api" not in names:
        if "eta-api" not in available:
            parser.error("Missing eta-api. Use a complete checkout of skills/.")
        names.append("eta-api")
    roots = {"codex": ".agents", "claude": ".claude"}
    targets = []
    for tool, folder in roots.items():
        if args.tool not in (tool, "both"):
            continue
        root = project / folder / "skills"
        if root.is_symlink() or root.parent.is_symlink():
            parser.error("Install manually for symlinked destinations: " + str(root))
        for name in names:
            dest = root / name
            src = available[name]
            if dest.is_symlink() or (dest.exists() and not dest.is_dir()):
                parser.error("Conflicting destination: " + str(dest))
            if dest.exists():
                print("Skipped existing", dest)
                continue
            if src in dest.parents:
                parser.error("Cannot install inside the source skill")
            targets.append((src, dest))
    for src, dest in targets:
        shutil.copytree(src, dest)
        print("Installed", dest)

if __name__ == "__main__":
    main()
