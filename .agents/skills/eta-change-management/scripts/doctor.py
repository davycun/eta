"""Read-only local diagnostics. Never print file contents or git errors."""
import re
import subprocess
from datetime import date
from pathlib import Path


def merged(branch, base=None):
    if not branch or branch == "main" or base == "":
        return False
    ref = "refs/heads/" + branch
    head = subprocess.run(["git", "rev-parse", "--verify", "--quiet", ref],
                          capture_output=True, text=True)
    if head.returncode or head.stdout.strip() == base:
        return False
    return subprocess.run(["git", "merge-base", "--is-ancestor", head.stdout.strip(),
                           "refs/heads/main"], capture_output=True).returncode == 0


def findings(path, row, main_row, active, terminal):
    state = row["状态"]
    if active and row.get("工作树管理") == "外部":
        yield "外部工作树由创建方管理"
    if state not in terminal:
        yield "未结束，核对接续点"
        try:
            if (date.today() - date.fromisoformat(row.get("更新日期", ""))).days >= 14:
                yield "至少 14 天未更新，核实进展"
        except ValueError:
            yield "日期待核实"
        if not active:
            yield "未找到匹配工作树，核实分支"
        recorded = row.get("合并") == "merged"
        if recorded and row.get("合并依据", "无") in ("无", ""):
            yield "缺少合并依据，请核实"
            recorded = False
        if recorded or merged(row["分支"], row.get("基线提交", "")):
            if row.get("验收") != "passed":
                yield "已合并待验收，请核对证据"
            else:
                yield "已合并且验收通过，核实收尾"
        elif main_row:
            yield "main 有记录，合并关系待核实"
        base = row.get("基线分支")
        if base and base != "main":
            if merged(base):
                yield "依赖分支已进主线，可能就绪，请联调"
            else:
                yield "依赖待核实"
    elif state == "done" and active:
        yield "已完成待清理，先核实授权"
    plan = path.with_name("plan.md")
    if plan.is_symlink():
        yield "计划为链接，请核实"
    elif plan.is_file():
        tasks = re.findall(r"^- \[([ xX])\] ", plan.read_text(encoding="utf-8"), re.M)
        if state in ("review", "done") and " " in tasks:
            yield "仍有未勾选任务，核对验收"
        elif tasks and " " not in tasks and state not in terminal | {"review"}:
            yield "任务全勾选，核实阶段"
    elif row.get("规模") in ("medium", "large") and state in ("review", "designing", "developing", "testing"):
        yield "计划缺失，请核实"


def inspect_changes(root, git, read_record, terminal):
    if git("branch", "--show-current") != "main" or (
            Path(git("rev-parse", "--path-format=absolute", "--git-common-dir")) != root.parents[1] / ".git"):
        raise ValueError("请在主仓库 main 运行 doctor")
    records = {}
    blocks = git("worktree", "list", "--porcelain", "-z").split("\0\0")
    conflicts = set()
    for index, block in enumerate(blocks, 1):
        parts = block.split("\0")
        tree = Path(parts[0].removeprefix("worktree "))
        branch = next((p.removeprefix("branch refs/heads/") for p in parts if p.startswith("branch refs/heads/")), "")
        folder = tree / "specs/changes"
        primary = folder == root
        if not folder.is_dir() or folder.is_symlink() or folder.parent.is_symlink():
            print(f"工作树 #{index} 或需求目录缺失，请核对 git worktree list")
            continue
        matched = []
        for path in sorted(folder.glob("*/readme.md")):
            key = path.parent.name
            if key == "archive":
                continue
            if not re.fullmatch("[a-z0-9-]+", key):
                print("异常编号，请核实")
                continue
            try:
                if path.is_symlink() or path.parent.is_symlink():
                    raise ValueError
                row = read_record(path)
            except (OSError, ValueError):
                print(key, "记录异常，请核实")
                continue
            if not primary and row["分支"] != branch:
                continue  # inherited copies from main
            matched.append(key)
            copies = records.setdefault(key, {})
            if not primary and "active" in copies:
                conflicts.add(key)
            copies["main" if primary else "active"] = (path, row)
        if not primary and len(matched) != 1:
            conflicts.update(matched)
            print(f"工作树 #{index} 匹配记录缺失或冲突，请核对 git worktree list")
    for key, copies in sorted(records.items()):
        if key in conflicts:
            print(key, "多个候选冲突，请核实工作树和分支")
            continue
        main_row = copies.get("main", (None, None))[1]
        active = "active" in copies
        path, row = copies.get("active") or copies["main"]
        if active and main_row and row != main_row:
            print(key, "主线与工作树记录不同，请核实")
            if main_row["状态"] in terminal:
                path, row = copies["main"]
        try:
            notes = list(findings(path, row, main_row, active, terminal))
        except (OSError, ValueError):
            notes = ["读取异常，请核实"]
        print(key, row["状态"], "，".join(notes) or "无提示")
