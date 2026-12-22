"""Manage Eta change records and independent Git worktrees."""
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


def git(*args, cwd=None):
    return subprocess.check_output(["git", *args], cwd=cwd, text=True).strip()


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


def create(root, records, args, *, destination=None):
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
        # Reuse the identifier from a previously previewed branch, even after midnight.
        candidate = (args.branch or "").split("/")[-1]
        if re.fullmatch(rf"[0-9]{{8}}-{args.slug}-[0-9a-f]{{6}}", candidate):
            key = candidate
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
    if git("check-ref-format", "--branch", args.base) != args.base:
        raise ValueError("请使用实际基线分支名")
    base_ref = f"refs/heads/{args.base}"
    commit = git("rev-parse", base_ref) if destination else git("merge-base", base_ref, "HEAD")
    if args.check_base:
        current = git("branch", "--show-current")
        if current != branch or current == args.base:
            raise ValueError(f"请先在独立需求分支 {branch} 上登记")
        if git("status", "--porcelain"):
            raise ValueError("工作区不干净，请先核对已有变更")
        if git("rev-parse", "HEAD") != git("rev-parse", base_ref):
            raise ValueError(f"当前提交与 {args.base} 不一致，请核对起点")
        if args.base == "main" and commit != git("rev-parse", "refs/remotes/origin/main"):
            raise ValueError("本地 main 与 origin/main 不一致，请先同步")
    if destination:
        root = destination(key, branch, commit)
        target = root / key
    if args.preview:
        print(branch)
        return
    extra = {"small": [], "medium": ["design", "tasks"],
             "large": ["requirements", "design", "tasks"]}[args.size]
    titles = {"requirements": "需求", "design": "设计", "tasks": "任务和验证"}
    links = " · ".join(f"[{titles[k]}]({k}.md)" for k in extra)

    def asset(name):
        return (ASSETS / (name + ".md")).read_text(encoding="utf-8")

    entry = asset("entry").format(key=key, branch=branch, issue=issue, today=today,
                                  base=args.base, commit=commit,
                                  title=args.title, owner=args.owner, kind=args.kind,
                                  modules=args.modules, details=links or asset("small").strip())
    files = {name + ".md": asset(name) for name in extra}
    files["readme.md"] = entry
    target.mkdir()
    for name, content in files.items():
        (target / name).write_text(content, encoding="utf-8")
    print(target / "readme.md")
    if not destination:
        print(f"关联分支 {branch}，未创建或切换 Git 分支")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    new = argparse.ArgumentParser(add_help=False)
    new.add_argument("slug")
    new.add_argument("--title")
    new.add_argument("--owner", required=True)
    new.add_argument("--modules")
    new.add_argument("--issue", type=int)
    new.add_argument("--branch")
    new.add_argument("--base", default="main", help="本地基线分支，默认 main")
    new.add_argument("--kind", choices=["feat", "fix", "refactor", "docs", "test", "chore"], default="feat")
    new.add_argument("--size", choices=["small", "medium", "large"], default="small")
    start = commands.add_parser("start", parents=[new], help="同步 main 并创建独立工作树")
    start.set_defaults(preview=False, check_base=False)
    start.add_argument("--redis-range", default="3-15")
    start.add_argument("--no-config", action="store_true")
    finish = commands.add_parser("finish", help="移除已合并的干净工作树")
    finish.add_argument("key")
    new = commands.add_parser("create", parents=[new])
    mode = new.add_mutually_exclusive_group()
    mode.add_argument("--preview", action="store_true", help="只输出建议分支名，不写入文件")
    mode.add_argument("--check-base", action="store_true", help="登记前核对需求分支、工作区和本地基线")
    commands.add_parser("list")
    commands.add_parser("current")
    args = parser.parse_args()

    root = Path(git("rev-parse", "--show-toplevel")) / "specs" / "changes"
    if not root.is_dir() or root.is_symlink() or root.parent.is_symlink():
        raise ValueError("请在包含 specs/changes 的 Eta 工作树运行")
    if args.command == "start":
        args.title = args.title or args.slug
        args.modules = args.modules or args.slug
    if args.command == "create" and (not args.title or not args.modules):
        parser.error("create 需要 --title 和 --modules")
    if args.command in ("start", "finish"):
        sys.dont_write_bytecode = True
        from worktrees import manage
        manage(root.parent.parent, args, git, create, read_record)
        return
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
