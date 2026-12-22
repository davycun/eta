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
        for number, size, count in [(12, "large", 4), (123, "medium", 3)]:
            self.create("upload", "--issue", str(number), "--size", size)
            self.assertEqual(len(list((self.changes / f"{number}-upload").glob("*.md"))), count)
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
        self.assertEqual(list(first.parent.iterdir()), [first])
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

    def test_invalid_inputs(self):
        for args in [("../bad",), ("retry", "--issue", "0"), ("retry", "--branch", "a b")]:
            self.create(*args, fails=True)
        self.assertEqual(self.git("status", "--porcelain"), "")


if __name__ == "__main__":
    unittest.main()
