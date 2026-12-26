"""Exercise the CLI with real branches in disposable Git repositories."""
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

CLI = Path(__file__).with_name("change.py").resolve()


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

    def test_invalid_inputs(self):
        for args in [("../bad",), ("retry", "--issue", "0"), ("retry", "--branch", "a b")]:
            self.create(*args, fails=True)
        self.assertEqual(self.git("status", "--porcelain"), "")


if __name__ == "__main__":
    unittest.main()
