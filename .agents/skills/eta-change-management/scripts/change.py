"""Manage Eta change records and independent Git worktrees."""
import argparse
import hashlib
import shutil
import tempfile
import re
import secrets
import subprocess
import sys
from datetime import date
from pathlib import Path

ASSETS = Path(__file__).resolve().parents[1] / "assets"
TRANSITIONS = {
    "draft": ("requirements_review",),
    "requirements_review": ("draft", "planning"),
    "planning": ("draft", "plan_review"),
    "plan_review": ("draft", "planning", "designing"),
    "designing": ("draft", "planning", "developing"),
    "developing": ("draft", "planning", "testing"),
    "testing": ("draft", "planning", "developing", "documenting"),
    "documenting": ("draft", "planning", "developing", "review"),
    "review": ("draft", "planning", "developing", "documenting"),
}
TOPICS = {"testing": "测试记录"}
GATES = {("requirements_review", "planning"): "requirements",
         ("plan_review", "designing"): "plan"}


SIZES = ("small", "medium", "large")
VERSIONS = {"requirements": "需求版本", "plan": "计划版本"}


def digest(content):
    """Only task completion, evidence sections and generated receipts are mutable."""
    content = re.sub(r"^## 进度与证据\n.*?(?=^## |\Z)", "", content, flags=re.M | re.S)
    content = re.sub(r"^## 确认记录 · \d{4}-\d\d-\d\d\n\n[^\n]+\n?", "", content, flags=re.M)
    content = re.sub(r"^- \[[xX]\] ", "- [ ] ", content, flags=re.M)
    return hashlib.sha256(content.strip().encode()).hexdigest()


def save_changes(changes, path, expected):
    """Publish entry last. Restore earlier writes on an ordinary I/O failure."""
    previous = {}
    with tempfile.TemporaryDirectory(dir=path.parent) as folder:
        for target, text in changes.items():
            tmp = Path(folder) / target.name
            tmp.write_text(text, encoding="utf-8")
            if target.exists():
                shutil.copymode(target, tmp)
        try:
            for target in changes:
                tmp = Path(folder) / target.name
                backup = tmp.with_suffix(".bak")
                if target.exists():
                    shutil.copy2(target, backup)
                tmp.replace(target)
                previous[target] = backup
            if read_record(path)["状态"] != expected:
                raise ValueError("状态回读不一致")
        except Exception:
            for target, backup in reversed(list(previous.items())):
                if backup.exists():
                    backup.replace(target)
                else:
                    target.unlink()
            raise


def phase(path, row, args):
    old, new = row["状态"], args.state
    if row["分支"] == "main":
        raise ValueError("请在独立需求分支上推进")
    size = row.get("规模")
    if size not in SIZES:
        raise ValueError("旧记录请沿用原流程，迁移前先确认")
    modern = row.get("流程版本") == "2"
    if modern and row["执行"] not in ("active", "partial"):
        raise ValueError("请先核实恢复条件并恢复执行")
    updates = {"状态": new, "更新日期": str(date.today())}
    if args.size:
        if not modern or new != "draft" or SIZES.index(args.size) <= SIZES.index(size):
            raise ValueError("仅新版退回 draft 时允许升级规模")
        size = updates["规模"] = args.size
    route = size if modern else "large"
    allowed = TRANSITIONS.get(old, ())
    if old == "draft":
        allowed = ({"small": "developing", "medium": "planning", "large": "requirements_review"}[route],)
    if route == "small" and old != "draft":
        allowed = tuple(x for x in allowed if x != "planning")
    if new not in allowed and not args.size:
        raise ValueError(f"不能从 {old} 进入 {new}")
    gate = GATES.get((old, new))
    if gate:
        if not args.confirmed or not args.confirmed.strip() or len(args.confirmed.splitlines()) != 1:
            raise ValueError("请先获得用户确认，再用 --confirmed 记录单行确认摘要")
    elif args.confirmed is not None:
        raise ValueError("仅通过确认节点时使用 --confirmed")
    topics = set(args.topic)
    if topics and new not in ("designing", "developing", "testing"):
        raise ValueError("仅在计划确认后生成专题")
    if new == "testing" and size == "large":
        topics.add("testing")
    docs = {"plan": "实施计划", **TOPICS}
    entry = path.read_text(encoding="utf-8")
    if path.is_symlink() or path.parent.is_symlink() or "## 文档导航\n" not in entry:
        raise ValueError("请核对入口与文档导航")
    files = {key: path.with_name(key + ".md") for key in ("requirements", *docs)}
    if any(p.is_symlink() or (p.exists() and not p.is_file()) for p in files.values()):
        raise ValueError("专题文件不能是链接或目录")
    required = [] if new == "draft" else ["requirements"]
    if route != "small" and new not in ("draft", "requirements_review", "planning"):
        required.append("plan")
    changes = {}
    if modern and new in ("draft", "planning"):
        updates["计划版本"] = "无"
        if new == "draft" or route == "medium":
            updates["需求版本"] = "无"
    for key in required:
        content = files[key].read_text(encoding="utf-8")
        version = digest(content)
        templates = [files[key].name] + (["small.md"] if key == "requirements" else [])
        if version == digest("") or any(version == digest((ASSETS / t).read_text(encoding="utf-8"))
                                        for t in templates):
            raise ValueError(f"请先完善 {key}.md")
        if modern and route != "small" and not (route == "medium" and new == "planning"):
            field = VERSIONS[key]
            if new == "requirements_review" or (new == "plan_review" and (key == "plan" or route == "medium")):
                updates[field] = version
            elif row.get(field) != version:
                raise ValueError(f"{key}.md 版本已变化，请退回并重新送审")
        if gate and (key == gate or route == "medium"):
            receipt = args.confirmed.strip() + (f"（版本 {version}）" if modern else "")
            changes[files[key]] = content + f"\n## 确认记录 · {date.today()}\n\n{receipt}\n"
    if new == "planning":
        topics.add("plan")
    for key in sorted(topics):
        if not files[key].exists():
            changes[files[key]] = (ASSETS / files[key].name).read_text(encoding="utf-8")
    links = [f"- [{title}]({key}.md)" for key, title in docs.items()
             if (files[key].exists() or files[key] in changes) and f"]({key}.md)" not in entry]
    if links:
        entry = entry.replace("## 文档导航\n", "## 文档导航\n\n" + "\n".join(links) + "\n", 1)
    header, body = entry.split("\n## ", 1)
    for field, value in updates.items():
        header, count = re.subn(rf"^- {field}：.*$", f"- {field}：{value}", header, flags=re.M)
        if count != 1 and (modern or field != "更新日期"):
            raise ValueError(f"请核对字段 {field}")
    changes[path] = header + "\n## " + body
    save_changes(changes, path, new)
    print(f"{old} → {new}，请同步当前接续点 {path}")


STATES = set(TRANSITIONS) | {"ready", "blocked", "paused", "done", "cancelled"}
TERMINAL = {"done", "cancelled"}


def git(*args, cwd=None):
    return subprocess.check_output(["git", *args], cwd=cwd, text=True).strip()


def read_record(path):
    header = path.read_text(encoding="utf-8").split("\n## ", 1)[0]
    fields = {}
    for key, value in re.findall(r"^- (编号|状态|分支|负责人|Issue|规模|流程版本|更新日期|执行|合并|验收|验收依据|合并依据|需求版本|计划版本|工作树管理|基线分支|基线提交)：(.*)$", header, re.M):
        if key in fields:
            raise ValueError(f"{path} 重复字段 {key}")
        fields[key] = value.strip()
    if (fields.get("编号") != path.parent.name or fields.get("状态") not in STATES
            or not fields.get("分支") or not fields.get("负责人") or not fields.get("Issue")):
        raise ValueError(f"请核对 {path} 的编号、状态、分支、负责人和 Issue")
    if "流程版本" in fields:
        if (fields["流程版本"] != "2" or fields.get("执行") not in ("active", "partial", "blocked", "paused")
                or fields.get("验收") not in ("pending", "passed", "failed")
                or fields.get("合并") not in ("pending", "merged")):
            raise ValueError("请核对流程版本及执行、验收、合并字段")
        if fields["状态"] == "done" and (
                fields["验收"] != "passed" or fields["合并"] != "merged"
                or any(fields.get(k, "无") in ("", "无") for k in ("验收依据", "合并依据"))):
            raise ValueError("done 需要验收通过和合并依据")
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
    def asset(name):
        return (ASSETS / (name + ".md")).read_text(encoding="utf-8")

    entry = asset("entry").format(key=key, branch=branch, issue=issue, today=today,
                                  base=args.base, commit=commit,
                                  title=args.title, owner=args.owner, kind=args.kind,
                                  modules=args.modules, size=args.size,
                                  management={"start": "Eta", "adopt": "外部"}.get(args.command, "手动"))
    files = {"requirements.md": asset("small" if args.size == "small" else "requirements")}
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
    new.add_argument("--size", choices=SIZES, default="large")
    for command, help_text in (("start", "同步 main 并创建独立工作树"),
                               ("adopt", "同步 main 并登记当前外部工作树")):
        action = commands.add_parser(command, parents=[new], help=help_text)
        action.set_defaults(preview=False, check_base=False)
        action.add_argument("--redis-range", default="3-15")
        action.add_argument("--no-config", action="store_true")
    finish = commands.add_parser("finish", help="移除已合并的干净工作树")
    finish.add_argument("key")
    new = commands.add_parser("create", parents=[new])
    mode = new.add_mutually_exclusive_group()
    mode.add_argument("--preview", action="store_true", help="只输出建议分支名，不写入文件")
    mode.add_argument("--check-base", action="store_true", help="登记前核对需求分支、工作区和本地基线")
    commands.add_parser("doctor", help="只读核对本地 main 和已登记工作树")
    commands.add_parser("list")
    commands.add_parser("current")
    step = commands.add_parser("phase", help="推进当前需求并按需生成文档")
    step.add_argument("--size", choices=SIZES, help="退回 draft 并升级规模")
    step.add_argument("state", choices=TRANSITIONS)
    step.add_argument("--confirmed", help="用户明确确认后的摘要")
    step.add_argument("--topic", action="append", choices=TOPICS, default=[])
    args = parser.parse_args()

    root = Path(git("rev-parse", "--show-toplevel")) / "specs" / "changes"
    if not root.is_dir() or root.is_symlink() or root.parent.is_symlink():
        raise ValueError("请在包含 specs/changes 的 Eta 工作树运行")
    if args.command == "doctor":
        sys.dont_write_bytecode = True
        from doctor import inspect_changes
        inspect_changes(root, git, read_record, TERMINAL)
        return
    if args.command in ("start", "adopt"):
        args.title = args.title or args.slug
        args.modules = args.modules or args.slug
    if args.command == "create" and (not args.title or not args.modules):
        parser.error("create 需要 --title 和 --modules")
    if args.command in ("start", "adopt", "finish"):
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
        if args.command == "phase":
            phase(matches[0], records[matches[0]], args)
        else:
            print(matches[0])


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit(str(exc))
