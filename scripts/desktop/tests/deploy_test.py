"""Verifica a preparação do ambiente sem tocar em Docker nem no .env real."""

from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import deploy


class DeployTest(unittest.TestCase):
    def test_existing_environment_is_never_touched(self):
        for name in (".env.main", ".env"):
            with tempfile.TemporaryDirectory() as directory, patch("deploy.subprocess.run") as run:
                (Path(directory) / name).write_text("ADMIN_PASSWORD=x\n")
                self.assertFalse(deploy.ensure_environment(Path(directory)))
                run.assert_not_called()

    def test_first_install_generates_secrets(self):
        with tempfile.TemporaryDirectory() as directory, patch("deploy.subprocess.run") as run:
            self.assertTrue(deploy.ensure_environment(Path(directory)))
            self.assertEqual(run.call_args.args[0][1:], ["--out", ".env.main"])

    def test_failure_stops_the_installation(self):
        with patch("deploy.ensure_environment", return_value=False), patch("deploy.Runtime") as runtime:
            runtime.return_value.validate.side_effect = RuntimeError("Docker indisponível")
            self.assertEqual(deploy.main(), 1)
            runtime.return_value.start.assert_not_called()


if __name__ == "__main__":
    unittest.main()
