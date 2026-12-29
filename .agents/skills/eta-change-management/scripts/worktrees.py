"""Serialize operations on the main checkout. Each agent edits its own worktree."""
import hashlib
import os
from pathlib import Path
import re

CONFIG = Path(".local/config_local.yml")


def check(value, message):
    if not value:
        raise ValueError(message)


def configuration(main, trees, key, limits):
    try:
        import yaml
    except ImportError:
        raise ValueError("请通过 uv --with pyyaml 运行，或指定 --no-config") from None

    def load(tree):
        path = tree / CONFIG
        check(not path.is_symlink() and not path.parent.is_symlink(), "配置不能使用符号链接")
        try:
            data = yaml.safe_load(path.read_text(encoding="utf-8"))
            for field in ("database", "redis", "id", "server", "monitor"):
                if not isinstance(data.get(field, {}), dict):
                    raise ValueError
            return data
        except (yaml.YAMLError, UnicodeError, AttributeError, ValueError):
            raise ValueError(f"请检查配置格式 {path}") from None

    source = load(main)
    db, redis = source.get("database", {}), source.get("redis", {})
    local = {"localhost", "127.0.0.1", "::1"}
    check(db.get("type") == "postgres" and all(c.get("host") in local for c in (db, redis)),
          "仅支持本机 PostgreSQL 与 Redis，其他环境请用 --no-config")
    match = re.fullmatch(r"(\d+)-(\d+)", limits)
    check(match, "预留范围格式为 3-15")
    low, high = map(int, match.groups())
    check(0 <= low <= high <= 1023, "请检查 Redis DB 预留范围")
    used, ports, nodes = set(), set(), set()
    for tree in trees:
        if not (tree / CONFIG).exists():
            continue
        cfg = load(tree)
        try:
            used.add(int(cfg.get("redis", {}).get("db", 0)))
            nodes.add(int(cfg.get("id", {}).get("node_id", 0)))
            for section, default in (("server", 8080), ("monitor", 6060)):
                ports.add(int(cfg.get(section, {}).get("port", default)))
        except (TypeError, ValueError):
            raise ValueError(f"请核对 DB、端口与节点号 {tree}") from None
    slot = next((i for i in range(low, high + 1) if i not in used), None)
    check(slot is not None, "预留 Redis DB 已用完")
    node = next((i for i in range(1, 32) if i not in nodes), None)
    check(node, "没有空闲节点号")

    def port(base):
        value = next(i for i in range(base + 1, 65536) if i not in ports)
        ports.add(value)
        return value

    def subset(obj, keys):
        return {k: obj[k] for k in keys.split() if k in obj}

    schema = "eta_wt_" + hashlib.sha256(key.encode()).hexdigest()[:12]
    result = {
        "migrate": True, "cron": {"enable": False},
        "database": dict(subset(db, "host port user password dbname type log_level slow_threshold max_open_cons max_idle_cons"),
                         schema=schema, schema_prefix=schema + "_"),
        "redis": dict(subset(redis, "host port username password"), db=slot),
        "id": dict(subset(source.get("id", {}), "epoch"), type="config", node_id=node),
        "server": dict(subset(source.get("server", {}), "env gin_mode api_doc_enable"),
                       host="127.0.0.1", port=port(8080)),
        "monitor": {"port": port(6060), "sentry_enable": False},
        "login": subset(source.get("login", {}), "pwd_validate_reg fail_lock_duration_minutes fail_lock_max_times fail_lock_lock_minutes"),
    }
    print(f"schema={schema} Redis DB={slot} HTTP={result['server']['port']} monitor={result['monitor']['port']}")
    return yaml.safe_dump(result, allow_unicode=True).encode()


def setup(tree, config, git):
    if config is None:
        return
    path = tree / CONFIG
    check(not path.parent.is_symlink() and not path.exists(), "已有本地配置或链接，停止写入")
    check(git("check-ignore", str(CONFIG), cwd=tree), "配置必须被 Git 忽略")
    path.parent.mkdir(mode=0o700, exist_ok=True)
    with os.fdopen(os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600), "wb") as f:
        f.write(config)
    marker = Path(git("rev-parse", "--absolute-git-dir", cwd=tree)) / "eta-config.sha256"
    marker.write_text(hashlib.sha256(config).hexdigest())


def finish(main, tree, trees, git, read_record):
    check(tree in trees and tree != main and not tree.is_symlink(), "未找到对应独立工作树")
    branch = git("branch", "--show-current", cwd=tree)
    entry = tree / "specs/changes" / tree.name / "readme.md"
    row = read_record(entry)
    check(row.get("工作树管理") in (None, "Eta", "手动"), "外部工作树由创建方管理，不能用 finish 移除")
    check(branch and branch != "main" and row["分支"] == branch, "分支和需求不匹配")
    check(not git("status", "--porcelain", "--untracked-files=all", cwd=tree), "存在未提交或未跟踪文件")
    head = git("rev-parse", "HEAD", cwd=tree)
    check(git("merge-base", head, "refs/remotes/origin/main") == head, "尚未核实该提交已合并")
    ignored = git("ls-files", "--others", "--ignored", "--exclude-standard", "-z", cwd=tree)
    if ignored:
        check(ignored == str(CONFIG) + "\0", "存在其他忽略文件，请先备份并移走")
        path = tree / CONFIG
        marker = Path(git("rev-parse", "--absolute-git-dir", cwd=tree)) / "eta-config.sha256"
        check(not path.is_symlink() and not path.parent.is_symlink() and marker.is_file()
              and marker.read_text() == hashlib.sha256(path.read_bytes()).hexdigest(),
              "本地配置未经工具生成或已修改，请先备份并移走")
    git("worktree", "remove", str(tree))
    print(f"已移除 {tree}，保留分支 {branch} 和服务数据")


def manage(current, args, git, create, read_record):
    try:
        import fcntl
    except ImportError:
        raise ValueError("工作树管理需要支持 flock 的系统，请改用手动工作树流程") from None
    common = Path(git("rev-parse", "--path-format=absolute", "--git-common-dir"))
    main = common.parent
    adopt = args.command == "adopt"
    check(main / ".git" == common and main.is_dir(), "未找到标准主仓库")
    if adopt:
        check(current != main and (current / ".git").is_file(), "adopt 仅用于独立工作树")
    else:
        check(current == main, "请从主仓库运行")
    with (common / "eta-worktrees.lock").open("a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise ValueError("其他会话正在管理工作树，请稍后重试") from None
        if adopt:
            branch = git("branch", "--show-current", cwd=current)
            check(branch and branch not in ("main", args.base), "请在独立需求分支运行，不能使用 detached HEAD")
            check(args.branch is None or args.branch == branch, "adopt 只能登记当前分支")
            args.branch = branch
        check(git("branch", "--show-current", cwd=main) == "main" and
              not git("status", "--porcelain", "--untracked-files=all", cwd=main),
              "主仓库必须位于干净的 main")
        git("pull", "--ff-only", "--no-autostash", "origin", "main", cwd=main)
        check(git("rev-parse", "HEAD", cwd=main) == git("rev-parse", "refs/remotes/origin/main"),
              "main 与 origin/main 不一致")
        fields = git("worktree", "list", "--porcelain", "-z").split("\0")
        trees = [Path(v[9:]) for v in fields if v.startswith("worktree ")]
        if adopt:
            check(fields.count(f"branch refs/heads/{args.branch}") == 1, "当前分支被多个工作树占用")
        parent = main.with_name(main.name + "-worktrees")
        check(current in trees and main in trees, "请核对当前工作树与主仓库")
        check(adopt or not parent.is_symlink(), "工作树父目录不能是链接")
        if args.command == "finish":
            check(re.fullmatch(r"[a-z0-9-]+", args.key), "请提供完整需求编号")
            finish(main, parent / args.key, trees, git, read_record)
            return

        records = {}
        for tree in trees:
            check(tree.is_dir(), "存在不可用工作树，请先核对 git worktree list")
            for path in (tree / "specs/changes").glob("*/readme.md"):
                if path.parent.name != "archive":
                    records[path] = read_record(path)
        if args.issue:
            prefix = f"{args.issue}-"
            for ref in git("for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes/origin").splitlines():
                if adopt and ref in (f"refs/heads/{args.branch}", f"refs/remotes/origin/{args.branch}"):
                    continue
                check(not ref.split("/")[-1].startswith(prefix), f"Issue 已有分支 {ref}")

        def destination(key, branch, commit):
            tree = current if adopt else parent / key
            if adopt:
                check(not git("status", "--porcelain", "--untracked-files=all", cwd=tree),
                      "当前工作区不干净，保留已有修改，请先核对需求")
                check(git("rev-parse", "HEAD", cwd=tree) == commit, "当前提交与基线不一致，请核对起点")
                path = tree / CONFIG
                check(not path.parent.is_symlink() and not path.is_symlink() and not path.exists(),
                      "已有本地配置或链接，请核对来源，不会覆盖")
            else:
                check(not tree.exists() and not tree.is_symlink(), f"目录已存在 {tree}")
            config = None if args.no_config else configuration(main, trees, key, args.redis_range)
            if not adopt:
                git("worktree", "add", "-b", branch, str(tree), commit)
            print(f"核对分支、current 和写权限后在此目录继续 {tree}")
            check(git("rev-parse", "HEAD", cwd=tree) == commit and
                  git("branch", "--show-current", cwd=tree) == branch, "工作树起点不符")
            root = tree / "specs/changes"
            check(root.is_dir() and not root.is_symlink() and not root.parent.is_symlink(), "需求目录异常")
            check(not (root / key).exists() and not (root / key).is_symlink(), "需求目录已存在")
            setup(tree, config, git)
            return root

        try:
            create(main / "specs/changes", records, args, destination=destination)
        except OSError as exc:
            raise ValueError(f"登记中断，请核对工作树、配置和需求目录后再接续：{exc}") from exc
