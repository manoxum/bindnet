"""O arranque de uma instalação por configurar, sem tocar na porta 80 real."""

from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import MagicMock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from local_panel import SETUP_URL, local_panel
from runtime import Runtime


class LocalPanelTest(unittest.TestCase):
    def answer(self, status, location="", body=b""):
        response = MagicMock(status=status, headers={"Location": location} if location else {})
        response.read.return_value = body
        with patch("local_panel.HTTPConnection") as connection:
            connection.return_value.getresponse.return_value = response
            return local_panel()

    def test_recognises_setup_and_chosen_domain(self):
        self.assertEqual(self.answer(200, body=b"<title>Configurar o Bindnet</title>"), SETUP_URL)
        self.assertEqual(self.answer(302, "https://admin.bindnet.casa.lan/"), "https://admin.bindnet.casa.lan")
        self.assertIsNone(self.answer(200, body=b"outra coisa"))
        self.assertIsNone(self.answer(302, "https://example.com/"))

    def test_unconfigured_install_opens_the_setup_on_localhost(self):
        with tempfile.TemporaryDirectory() as directory:
            runtime = Runtime(directory, report=lambda message: None)
            with patch("runtime.local_panel", return_value=SETUP_URL):
                runtime.wait_ready()
            with patch.object(runtime, "run") as run:
                runtime.open_browser()
                run.assert_called_once_with(["xdg-open", SETUP_URL])


if __name__ == "__main__":
    unittest.main()
