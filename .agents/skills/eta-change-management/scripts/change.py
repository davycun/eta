"""Manage a worktree's Eta change records without changing Git state."""
import argparse
import re
import secrets
import subprocess
import sys
from datetime import date
from pathlib import Path

ASSETS = Path(__file__).resolve().parents[1] / "assets"
STATES = {"draft", "ready", "developing", "testing", "review", "blocked",
          "paused", "done", "cancelled"}
TERMINAL = {"done", "cancelled"}


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def read_record(path):
    header = path.read_text(encoding="utf-8").split("\n## ", 1)[0]
    fields = {}
    for key, value in re.findall(r"^- (编号|状态|分支|负责人|Issue)：(.*)$", header, re.M):
        if key in fields:
            raise ValueError(f"{path} 重复字段 {key}")
        fields[key] = value.strip()
    if (fields.get("编号") != path.parent.name or fields.get("状态") not in STATES
            or not fields.get("分支") or not fields.get("负责人") or not fields.get("Issue")):
        raise ValueError(f"请核对 {path} 的编号、状态、分支、负责人和 Issue")
    return fields


def create(root, records, args):
    if not re.fullmatch(r"[a-z][a-z0-9]*(?:-[a-z0-9]+)*", args.slug):
        raise ValueError("slug 使用小写英文开头，后续可含数字和单个连接号")
    if args.issue is not None and args.issue < 1:
        raise ValueError("Issue 编号必须为正整数")
    for value in (args.title, args.owner, args.modules, args.branch or "-"):
        if not value.strip() or len(value.splitlines()) != 1 or value != value.strip():
            raise ValueError("标题、负责人、模块和分支必须为非空单行文本，去掉首尾空白")
    today = date.today()
    issue = f"#{args.issue}" if args.issue else "无"
    if args.issue:
        for path, row in records.items():
            if row["Issue"] == issue:
                raise ValueError(f"{issue} 已登记在 {path}")
        for path in root.glob("archive/*/*/readme.md"):
            if read_record(path)["Issue"] == issue:
                raise ValueError(f"{issue} 已归档在 {path}")
        key = f"{args.issue}-{args.slug}"
    else:
        key = f"{today:%Y%m%d}-{args.slug}-{secrets.token_hex(3)}"
    branch = args.branch or f"{args.kind}/{key}"
    if git("check-ref-format", "--branch", branch) != branch:
        raise ValueError("请使用实际分支名")
    for path, row in records.items():
        if row["分支"] == branch and row["状态"] not in TERMINAL:
            raise ValueError(f"分支已关联 {path}")
    target = root / key
    if target.exists() or any(root.glob(f"archive/*/{key}")):
        raise ValueError(f"需求编号已使用 {key}")
    extra = {"small": [], "medium": ["design", "tasks"],
             "large": ["requirements", "design", "tasks"]}[args.size]
    titles = {"requirements": "需求", "design": "设计", "tasks": "任务和验证"}
    links = " · ".join(f"[{titles[k]}]({k}.md)" for k in extra)

    def asset(name):
        return (ASSETS / (name + ".md")).read_text(encoding="utf-8")

    entry = asset("entry").format(key=key, branch=branch, issue=issue, today=today,
                                  title=args.title, owner=args.owner, kind=args.kind,
                                  modules=args.modules, details=links or asset("small").strip())
    files = {name + ".md": asset(name) for name in extra}
    files["readme.md"] = entry
    target.mkdir()
    for name, content in files.items():
        (target / name).write_text(content, encoding="utf-8")
    print(target / "readme.md")
    print(f"关联分支 {branch}，未创建或切换 Git 分支")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    new = commands.add_parser("create")
    new.add_argument("slug")
    new.add_argument("--title", required=True)
    new.add_argument("--owner", required=True)
    new.add_argument("--modules", required=True)
    new.add_argument("--issue", type=int)
    new.add_argument("--branch")
    new.add_argument("--kind", choices=["feat", "fix", "refactor", "docs", "test", "chore"], default="feat")
    new.add_argument("--size", choices=["small", "medium", "large"], default="small")
    commands.add_parser("list")
    commands.add_parser("current")
    args = parser.parse_args()

    root = Path(git("rev-parse", "--show-toplevel")) / "specs" / "changes"
    if not root.is_dir() or root.is_symlink() or root.parent.is_symlink():
        raise ValueError("请在包含 specs/changes 的 Eta 工作树运行")
    records = {p: read_record(p) for p in sorted(root.glob("*/readme.md"))
               if p.parent.name != "archive"}
    if args.command == "create":
        create(root, records, args)
    elif args.command == "list":
        for path, row in records.items():
            print(row["编号"], row["状态"], row["负责人"], row["分支"], sep="\t")
    else:
        branch = git("branch", "--show-current")
        if not branch:
            raise ValueError("当前为 detached HEAD，请指定需求编号")
        matches = [p for p, r in records.items()
                   if r["分支"] == branch and r["状态"] not in TERMINAL]
        if len(matches) != 1:
            raise ValueError(f"分支 {branch} 匹配 {len(matches)} 项，请运行 list 并确认需求")
        print(matches[0])


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit(str(exc))
