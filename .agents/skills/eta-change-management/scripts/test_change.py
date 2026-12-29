"""Exercise the CLI with real branches in disposable Git repositories."""
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

CLI = Path(__file__).with_name("change.py").resolve()
sys.dont_write_bytecode = True


class ChangeTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve() / "repo"
        self.changes = self.root / "specs/changes"
        self.changes.mkdir(parents=True)
        (self.changes / "readme.md").write_text("# Changes\n")
        self.git("init", "-q", "-b", "main")
        self.commit()

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root, text=True).strip()

    def commit(self):
        self.git("add", "specs")
        self.git("-c", "user.name=Test", "-c", "user.email=test@example.org",
                 "-c", "commit.gpgsign=false", "commit", "-qm", "fixture")

    def cli(self, *args, cwd=None, fails=False):
        result = subprocess.run([sys.executable, CLI, *args], cwd=cwd or self.root,
                                capture_output=True, text=True)
        if fails:
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(result.stdout, "")
            return result.stderr
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout.strip()

    def create(self, slug, *args, **kwargs):
        return self.cli("create", slug, "--title", "测试", "--modules", "file",
                        "--owner", "alice", *args, **kwargs)

    def test_worktrees_and_issue_numbers(self):
        for number, size in [(12, "large"), (123, "medium")]:
            self.create("upload", "--issue", str(number), "--size", size)
            self.assertEqual({p.name for p in (self.changes / f"{number}-upload").glob("*.md")},
                             {"readme.md", "requirements.md"})
        self.assertEqual(self.git("branch", "--show-current"), "main")
        self.assertIn("匹配 0", self.cli("current", fails=True))
        self.commit()
        self.git("switch", "-qc", "feat/12-upload")
        other = self.root.parent / "second"
        self.git("worktree", "add", "-q", "-b", "feat/123-upload", str(other))
        self.assertEqual(Path(self.cli("current", cwd=self.changes)),
                         self.changes / "12-upload/readme.md")
        self.assertEqual(Path(self.cli("current", cwd=other)),
                         other / "specs/changes/123-upload/readme.md")
        self.assertEqual(len(self.cli("list").splitlines()), 2)
        self.git("switch", "-q", "--detach")
        self.assertIn("detached HEAD", self.cli("current", fails=True))

    def test_generated_keys_and_conflicts(self):
        first = Path(self.create("retry", "--branch", "main").splitlines()[0])
        second = Path(self.create("retry").splitlines()[0])
        self.assertNotEqual(first, second)
        self.assertRegex(first.parent.name, r"^\d{8}-retry-[0-9a-f]{6}$")
        self.assertEqual(set(first.parent.iterdir()), {first, first.with_name("requirements.md")})
        self.assertIn("已关联", self.create("another", "--branch", "main", fails=True))
        second.write_text(second.read_text().replace("feat/" + second.parent.name, "main"))
        self.assertIn("匹配 2", self.cli("current", fails=True))
        # Legacy terminal records predate separate acceptance and merge evidence.
        second.write_text(second.read_text().replace("- 流程版本：2\n", ""))
        for status in ("done", "cancelled"):
            second.write_text(second.read_text().replace("draft", status))
            self.assertEqual(Path(self.cli("current")), first)
            second.write_text(second.read_text().replace(status, "draft"))
        second.write_text("invalid")
        self.assertIn("核对", self.cli("current", fails=True))

    def test_duplicate_and_archived_issue(self):
        entry = Path(self.create("feature", "--issue", "42").splitlines()[0])
        self.assertIn("已登记", self.create("again", "--issue", "42", fails=True))
        target = self.changes / "archive/2026"
        target.mkdir(parents=True)
        entry.parent.rename(target / entry.parent.name)
        self.assertEqual(self.cli("list"), "")
        self.assertIn("已归档", self.create("again", "--issue", "42", fails=True))

    def test_preview_and_checked_registration(self):
        start = self.git("rev-parse", "HEAD")
        self.git("update-ref", "refs/remotes/origin/main", start)
        branch = self.create("retry", "--preview")
        self.assertRegex(branch, r"^feat/[0-9]{8}-retry-[0-9a-f]{6}$")
        self.assertEqual(self.git("status", "--porcelain"), "")
        args = ("--branch", branch, "--check-base")
        self.assertIn("独立需求", self.create("retry", *args, fails=True))
        self.git("switch", "-qc", branch)
        other = self.root / "untouched"
        other.write_text("local")
        self.assertIn("工作区", self.create("retry", *args, fails=True))
        self.assertEqual(other.read_text(), "local")
        other.unlink()
        self.create("retry", *args)
        entry = Path(self.cli("current"))
        self.assertEqual(entry.parent.name, branch.split("/")[1])
        self.assertIn("- 基线分支：main", entry.read_text())
        self.assertIn("- 基线提交：" + start, entry.read_text())
        entry.write_text("\n".join(line for line in entry.read_text().splitlines()
                                   if not line.startswith("- 基线")))
        self.assertEqual(self.cli("current"), str(entry))

    def test_stale_main_and_dependency(self):
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        (self.changes / "readme.md").write_text("next")
        self.commit()
        self.git("branch", "feat/parent")
        args = ("--issue", "15")
        branch = self.create("retry", *args, "--preview")
        self.assertEqual(branch, "feat/15-retry")
        self.git("switch", "-qc", branch)
        args += ("--check-base",)
        self.assertIn("origin/main", self.create("retry", *args, fails=True))
        self.assertEqual(self.git("status", "--porcelain"), "")
        self.create("retry", *args, "--base", "feat/parent")
        self.assertIn("- 基线分支：feat/parent", Path(self.cli("current")).read_text())

    def test_wrong_start(self):
        self.git("switch", "-qc", "fix/1-retry")
        (self.changes / "readme.md").write_text("next")
        self.commit()
        err = self.create("retry", "--kind", "fix", "--issue", "1",
                          "--check-base", fails=True)
        self.assertIn("当前提交", err)
        self.assertEqual(self.cli("list"), "")

    def origin(self):
        (self.root / ".gitignore").write_text(".local/\n")
        self.git("add", ".gitignore")
        self.commit()
        origin = self.root.parent / "origin.git"
        self.git("clone", "-q", "--bare", ".", str(origin))
        self.git("remote", "add", "origin", str(origin))
        local = self.root / ".local"
        local.mkdir()
        (local / "config_local.yml").write_text(
            "database: {type: postgres, host: localhost, schema: demo}\n"
            "redis: {host: localhost, db: 3}\n"
            "server: {port: 8081}\nid: {node_id: 1}\n"
            "third: {datlas_password: dummy}\n")
        (local / ".env").write_text("ignored")
        return self.root.parent / "repo-worktrees"

    def start(self, num, *args, **kwargs):
        return self.cli("start", "demo", "--owner", "alice", "--issue", str(num), *args, **kwargs)

    def test_adopt_existing_workspace(self):
        import yaml
        parent = self.origin()
        self.start(70)
        tree = self.root.parent / "Orca workspace"
        self.git("worktree", "add", "-qb", "alice/question", str(tree))
        before = self.git("worktree", "list", "--porcelain")
        args = ("adopt", "reuse", "--owner", "alice", "--size", "small")
        self.cli(*args, cwd=tree / "specs")
        entry = Path(self.cli("current", cwd=tree))
        self.assertIn("工作树管理：外部", entry.read_text())
        self.assertIn("分支：alice/question", entry.read_text())
        self.assertEqual(before, self.git("worktree", "list", "--porcelain"))
        report = self.cli("doctor")
        self.assertIn(entry.parent.name, report)
        self.assertIn("外部工作树", report)
        config = tree / ".local/config_local.yml"
        original = config.read_bytes()
        self.assertEqual(config.stat().st_mode & 0o777, 0o600)
        other = yaml.safe_load((parent / "70-demo/.local/config_local.yml").read_text())
        data = yaml.safe_load(original)
        for section, field in (("redis", "db"), ("database", "schema"), ("id", "node_id"),
                               ("server", "port"), ("monitor", "port")):
            self.assertNotEqual(other[section][field], data[section][field])
        entry.with_name("requirements.md").write_text("修复目录登记并检查配置隔离。")
        self.cli("phase", "developing", cwd=tree)
        self.assertIn("已关联", self.cli(*args, cwd=tree, fails=True))
        self.assertEqual(config.read_bytes(), original)
        self.assertEqual(self.git("status", "--porcelain"), "")

    def test_adopt_no_config_and_external_finish(self):
        parent = self.origin()
        tree = parent / "42-demo"
        self.git("worktree", "add", "-qb", "alice/42-demo", str(tree))
        self.cli("adopt", "demo", "--owner", "alice", "--issue", "42", "--no-config", cwd=tree)
        self.assertFalse((tree / ".local").exists())
        self.assertIn("已有分支", self.start(42, fails=True))
        self.git("-C", str(tree), "add", "specs")
        self.git("-C", str(tree), "-c", "user.name=Test", "-c", "user.email=test@example.org",
                 "-c", "commit.gpgsign=false", "commit", "-qm", "external")
        self.git("push", "-q", "origin", "alice/42-demo:main")
        self.assertIn("外部工作树", self.cli("finish", "42-demo", fails=True))
        self.assertTrue(tree.exists())

    def test_adopt_duplicate_branch_and_issue(self):
        self.origin()
        tree = self.root.parent / "external"
        self.git("worktree", "add", "-qb", "alice/demo", str(tree))
        extra = self.root.parent / "also"
        self.git("worktree", "add", "-q", "--force", str(extra), "alice/demo")
        args = ("adopt", "demo", "--owner", "alice", "--issue", "84")
        self.assertIn("多个工作树", self.cli(*args, cwd=tree, fails=True))
        self.git("worktree", "remove", str(extra))
        self.cli(*args, cwd=tree)
        self.assertIn("已登记", self.start(84, fails=True))

    def test_adopt_rejects_unsafe_targets(self):
        import fcntl
        self.origin()
        tree = self.root.parent / "external"
        self.git("worktree", "add", "-q", "--detach", str(tree))
        args = ("adopt", "demo", "--owner", "alice")
        self.assertIn("独立工作树", self.cli(*args, fails=True))
        self.assertIn("detached", self.cli(*args, cwd=tree, fails=True))
        self.git("-C", str(tree), "switch", "-qc", "alice/other")
        self.assertIn("当前分支", self.cli(*args, "--branch", "other", cwd=tree, fails=True))
        with (self.root / ".git/eta-worktrees.lock").open("a") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            self.assertIn("其他会话", self.cli(*args, cwd=tree, fails=True))
        self.git("config", "status.showUntrackedFiles", "no")
        local = tree / "notes"
        local.write_text("keep")
        self.assertIn("不干净", self.cli(*args, cwd=tree, fails=True))
        self.assertEqual(local.read_text(), "keep")
        local.unlink()
        config = tree / ".local/config_local.yml"
        config.parent.mkdir()
        config.write_text("keep")
        self.assertIn("已有本地配置", self.cli(*args, cwd=tree, fails=True))
        self.assertEqual(config.read_text(), "keep")
        config.unlink()
        config.symlink_to(tree / "missing")
        self.assertIn("链接", self.cli(*args, "--no-config", cwd=tree, fails=True))
        config.unlink()
        head = self.git("rev-parse", "HEAD")
        (self.changes / "readme.md").write_text("new main")
        self.commit()
        self.git("push", "-q", "origin", "main")
        self.assertIn("基线", self.cli(*args, cwd=tree, fails=True))
        self.assertEqual(self.git("-C", str(tree), "rev-parse", "HEAD"), head)
        self.assertFalse(config.exists())
        self.assertEqual(self.cli("list", cwd=tree), "")

    def test_isolated_worktrees(self):
        import yaml
        parent = self.origin()
        configs = []
        for num in (70, 71):
            self.start(num)
            tree = parent / f"{num}-demo"
            self.assertEqual(Path(self.cli("current", cwd=tree)).parent.name, tree.name)
            config = tree / ".local/config_local.yml"
            self.assertEqual(config.stat().st_mode & 0o777, 0o600)
            self.assertFalse((tree / ".local/.env").exists())
            data = yaml.safe_load(config.read_text())
            self.assertNotIn("third", data)
            self.assertFalse(data["cron"]["enable"])
            configs.append(data)
        self.assertEqual([c["redis"]["db"] for c in configs], [4, 5])
        for section, key in (("database", "schema"), ("server", "port"),
                             ("monitor", "port"), ("id", "node_id")):
            self.assertNotEqual(configs[0][section][key], configs[1][section][key])
        self.assertEqual(self.git("branch", "--show-current"), "main")
        self.assertEqual(self.git("status", "--porcelain"), "")
        self.assertIn("已用完", self.start(72, "--redis-range", "3-5", fails=True))
        self.assertFalse((parent / "72-demo").exists())
        self.assertIn("已有分支", self.start(70, fails=True))
        self.assertIn("主仓库", self.start(73, cwd=parent / "71-demo", fails=True))

    def test_only_remove_clean_merged_tree(self):
        tree = self.origin() / "42-demo"
        self.start(42)
        finish = ("finish", "42-demo")
        self.assertIn("未提交", self.cli(*finish, fails=True))
        self.git("-C", str(tree), "add", "specs")
        self.git("-C", str(tree), "-c", "user.name=Test", "-c", "user.email=test@example.org",
                 "-c", "commit.gpgsign=false", "commit", "-qm", "record")
        self.assertIn("未核实", self.cli(*finish, fails=True))
        self.git("push", "-q", "origin", "feat/42-demo:main")
        private = tree / ".local/notes"
        private.write_text("keep")
        self.assertIn("忽略文件", self.cli(*finish, fails=True))
        self.assertEqual(private.read_text(), "keep")
        private.unlink()
        cfg = tree / ".local/config_local.yml"
        original = cfg.read_bytes()
        cfg.write_text("modified")
        self.assertIn("已修改", self.cli(*finish, fails=True))
        cfg.write_bytes(original)
        self.cli(*finish)
        self.assertFalse(tree.exists())
        self.assertEqual(self.git("rev-parse", "feat/42-demo"), self.git("rev-parse", "main"))

    def test_remote_config_and_custom_range(self):
        import yaml
        parent = self.origin()
        config = self.root / ".local/config_local.yml"
        local = config.read_text()
        config.write_text(local.replace("localhost", "remote.example"))
        self.assertIn("仅支持本机", self.start(18, fails=True))
        self.assertFalse(parent.exists())
        config.write_text(local)
        self.start(18, "--redis-range", "9-11")
        data = yaml.safe_load((parent / "18-demo/.local/config_local.yml").read_text())
        self.assertEqual(data["redis"]["db"], 9)
        self.assertIn("完整需求编号", self.cli("finish", "../repo", fails=True))

    def test_no_config_and_busy(self):
        import fcntl
        parent = self.origin()
        with (self.root / ".git/eta-worktrees.lock").open("a") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            self.assertIn("其他会话", self.start(5, fails=True))
        self.cli("start", "retry", "--owner", "alice", "--no-config")
        tree, = parent.iterdir()
        self.assertFalse((tree / ".local").exists())
        self.assertEqual(Path(self.cli("current", cwd=tree)).parent.name, tree.name)
        self.git("config", "status.showUntrackedFiles", "no")
        (self.root / "local").write_text("dirty")
        self.assertIn("干净", self.start(6, fails=True))

    def test_phase_gates(self):
        self.git("switch", "-qc", "feat/23-demo")
        self.create("demo", "--issue", "23", "--size", "large")
        entry = Path(self.cli("current"))
        req = entry.with_name("requirements.md")
        plan = entry.with_name("plan.md")
        self.assertIn("不能", self.cli("phase", "developing", fails=True))
        self.assertIn("完善", self.cli("phase", "requirements_review", fails=True))
        req.write_text("FR-001 记录测试结果")
        self.cli("phase", "requirements_review")
        self.assertIn("用户确认", self.cli("phase", "planning", fails=True))
        self.assertFalse(plan.exists())
        self.cli("phase", "planning", "--confirmed", "用户接受 FR-001")
        self.assertIn("用户接受 FR-001", req.read_text())
        self.assertIn("完善", self.cli("phase", "plan_review", fails=True))
        plan.write_text("T001 验证 FR-001")
        self.cli("phase", "plan_review")
        self.assertIn("用户确认", self.cli("phase", "designing", fails=True))
        self.assertFalse(entry.with_name("design.md").exists())
        self.cli("phase", "planning")
        self.assertEqual(plan.read_text(), "T001 验证 FR-001")
        self.cli("phase", "plan_review")
        self.cli("phase", "designing", "--confirmed", "接受任务")
        self.assertIn("接受任务", plan.read_text())
        for topic in ("api", "database", "design"):
            self.cli("phase", "developing", "--topic", topic, fails=True)
            self.assertFalse(entry.with_name(topic + ".md").exists())
        self.cli("phase", "developing", "--topic", "testing")
        testing = entry.with_name("testing.md")
        testing.write_text("TC-001")
        for state in ("testing", "documenting", "review"):
            self.cli("phase", state)
        self.assertEqual(testing.read_text(), "TC-001")
        self.assertEqual(len(list(entry.parent.glob("*.md"))), 4)
        for name in ("requirements", "plan", "testing"):
            self.assertTrue(entry.with_name(name + ".md").exists())
            self.assertIn(f"]({name}.md)", entry.read_text())
        self.assertIn("不能", self.cli("phase", "testing", fails=True))

    def test_small_and_legacy(self):
        self.git("switch", "-qc", "feat/44-demo")
        self.create("demo", "--issue", "44")
        entry = Path(self.cli("current"))
        entry.write_text(entry.read_text().replace("- 流程版本：2\n", "").replace("规模：large", "规模：small"))
        entry.with_name("requirements.md").write_text("FR-001")
        self.cli("phase", "requirements_review")
        self.cli("phase", "planning", "--confirmed", "确认功能")
        entry.with_name("plan.md").write_text("T001")
        self.cli("phase", "plan_review")
        self.cli("phase", "designing", "--confirmed", "确认任务")
        self.assertEqual(len(list(entry.parent.glob("*.md"))), 3)
        entry.write_text(entry.read_text().replace("- 规模：small", "").replace("designing", "ready"))
        self.assertEqual(self.cli("current"), str(entry))
        self.assertIn("旧记录", self.cli("phase", "developing", fails=True))

    def sample(self, size):
        self.git("switch", "-qc", "feat/31-demo")
        self.create("demo", "--issue", "31", "--size", size)
        entry = Path(self.cli("current"))
        entry.with_name("requirements.md").write_text("FR-001 test")
        return entry

    def test_spaces_pause_and_upgrade(self):
        entry = self.sample("small")
        entry.write_text(entry.read_text().replace("状态：draft", "状态： draft  "))
        self.cli("phase", "developing")
        self.assertIn("状态：developing", entry.read_text())
        self.assertFalse(entry.with_name("plan.md").exists())
        entry.write_text(entry.read_text().replace("执行：active", "执行：paused"))
        self.assertIn("恢复", self.cli("phase", "testing", fails=True))
        entry.write_text(entry.read_text().replace("执行：paused", "执行：partial"))
        self.cli("phase", "testing")
        self.cli("phase", "draft", "--size", "large")
        self.cli("phase", "developing", fails=True)
        self.cli("phase", "draft", "--size", "small", fails=True)
        self.cli("phase", "requirements_review")
        self.cli("phase", "planning", fails=True)
        entry.write_text(entry.read_text().replace("- 状态：", "- 状态：draft\n- 状态："))
        self.assertIn("重复", self.cli("phase", "draft", fails=True))

    def test_medium_joint_review(self):
        entry = self.sample("medium")
        req, plan = entry.with_name("requirements.md"), entry.with_name("plan.md")
        self.cli("phase", "planning")
        plan.write_text("- [ ] T001 开发\n\n## 进度与证据\n")
        self.cli("phase", "plan_review")
        self.cli("phase", "designing", fails=True)
        req.write_text("FR-001 new")
        self.assertIn("版本", self.cli("phase", "designing", "--confirmed", "ok", fails=True))
        self.assertNotIn("确认记录", plan.read_text())
        self.cli("phase", "planning")
        self.cli("phase", "plan_review")
        self.cli("phase", "designing", "--confirmed", "联合确认")
        for file in (req, plan):
            self.assertIn("联合确认", file.read_text())
        plan.write_text(plan.read_text().replace("[ ]", "[x]").replace("进度与证据", "进度与证据\n通过"))
        self.cli("phase", "developing")
        plan.write_text(plan.read_text() + "\n## 新范围\nT002")
        self.assertIn("版本", self.cli("phase", "testing", fails=True))
        self.assertIn("状态：developing", entry.read_text())

    def test_receipt_rollback(self):
        from unittest.mock import patch
        import argparse
        import change
        entry = self.sample("large")
        self.cli("phase", "requirements_review")
        before = {p: p.read_bytes() for p in entry.parent.iterdir()}
        replace = Path.replace

        def fail_entry(tmp, target):
            if target == entry:
                raise OSError("simulated")
            return replace(tmp, target)

        args = argparse.Namespace(state="planning", confirmed="ok", topic=[], size=None)
        with patch.object(Path, "replace", fail_entry), self.assertRaises(OSError):
            change.phase(entry, change.read_record(entry), args)
        self.assertEqual(before, {p: p.read_bytes() for p in entry.parent.iterdir()})

    def test_doctor_and_completion(self):
        self.create("demo", "--issue", "31")
        entry = self.changes / "31-demo/readme.md"
        self.assertIn("规模：large", entry.read_text())
        self.commit()
        other = self.root.parent / "feature"
        self.git("worktree", "add", "-q", "-b", "feat/31-demo", str(other))
        self.assertIn("已合并待验收", self.cli("doctor"))
        text = entry.read_text().replace("状态：draft", "状态：done")
        entry.write_text(text)
        self.assertIn("验收", self.cli("list", fails=True))
        entry.write_text(text.replace("合并：pending", "合并：merged").replace("验收：pending", "验收：passed")
                         .replace("依据：无", "依据：test"))
        entry.with_name("plan.md").write_text("- [ ] secret-value")
        before = self.git("status", "--porcelain")
        out = self.cli("doctor")
        self.assertIn("已完成待清理", out)
        self.assertIn("未勾选", out)
        self.assertNotIn("secret-value", out)
        self.assertEqual(before, self.git("status", "--porcelain"))
        self.cli("doctor", cwd=other, fails=True)

    def test_unmerged_doctor(self):
        import re
        self.create("demo", "--issue", "31")
        entry = self.changes / "31-demo/readme.md"
        entry.write_text(re.sub("更新日期：.*", "更新日期：2000-01-01", entry.read_text()))
        self.commit()
        self.git("branch", "feat/upstream")
        other = self.root.parent / "feature"
        self.git("worktree", "add", "-q", "-b", "feat/31-demo", str(other))
        active = other / "specs/changes/31-demo/readme.md"
        active.write_text(active.read_text().replace("基线分支：main", "基线分支：feat/upstream"))
        self.git("-C", str(other), "-c", "user.name=Test", "-c", "user.email=test@example.org",
                 "-c", "commit.gpgsign=false", "commit", "-qam", "divergent")
        entry.write_bytes(active.read_bytes())
        self.commit()
        before = self.git("show-ref")
        out = self.cli("doctor")
        self.assertIn("14 天", out)
        self.assertIn("依赖分支", out)
        self.assertIn("合并关系待核实", out)
        self.assertNotIn("已合并待验收", out)
        self.assertEqual(before, self.git("show-ref"))
        self.assertEqual(entry.read_bytes(), active.read_bytes())

    def test_doctor_conflicting_records(self):
        self.create("demo", "--issue", "31")
        self.commit()
        for name in ("one", "two"):
            tree = self.root.parent / name
            self.git("worktree", "add", "-q", "-b", name, str(tree))
            entry = tree / "specs/changes/31-demo/readme.md"
            entry.write_text(entry.read_text().replace("feat/31-demo", name))
        self.assertIn("31-demo 多个候选冲突", self.cli("doctor"))

    def test_skill_routes_and_links(self):
        import re
        root = CLI.parents[4]
        agents = root / "AGENTS.md"
        skills = sorted((root / ".agents/skills").glob("eta-*/SKILL.md"))
        self.assertTrue(skills)
        for skill in skills:
            self.assertIn(f"]({skill.relative_to(root)})", agents.read_text())
            self.assertIn(f"name: {skill.parent.name}\n", skill.read_text())
        for page in [agents, root / "specs/changes/readme.md", *skills]:
            for link in re.findall(r"\]\(([^ )]+)\)", page.read_text()):
                if "://" not in link:
                    self.assertTrue((page.parent / link.split("#")[0]).exists(), (page, link))
        workflow = (root / ".agents/skills/eta-workflow/SKILL.md").read_text()
        for name, count in [("Quick", 0), ("Small", 0), ("Medium", 1), ("Large", 2)]:
            self.assertIn(f"| {name} | {count} |", workflow)

    def test_large_version_and_wrong_branch(self):
        entry = self.sample("large")
        self.cli("phase", "requirements_review")
        self.git("switch", "-qc", "feat/other")
        self.cli("phase", "planning", "--confirmed", "ok", fails=True)
        self.git("switch", "-q", "feat/31-demo")
        self.cli("phase", "planning", "--confirmed", "ok")
        entry.with_name("requirements.md").write_text("FR-001 changed")
        entry.with_name("plan.md").write_text("T001")
        self.assertIn("版本", self.cli("phase", "plan_review", fails=True))
        self.cli("phase", "draft")
        self.cli("phase", "requirements_review")
        self.cli("phase", "planning", fails=True)

    def test_invalid_inputs(self):
        for args in [("../bad",), ("retry", "--issue", "0"), ("retry", "--branch", "a b")]:
            self.create(*args, fails=True)
        self.assertEqual(self.git("status", "--porcelain"), "")


if __name__ == "__main__":
    unittest.main()
