"""Pergunta ao nginx deste computador onde está o painel."""

from http.client import HTTPConnection, HTTPException
import re

SETUP_URL = "http://localhost"
PANEL = re.compile(r"^(https://admin\.bindnet\.[a-z0-9.-]+)/$")


def local_panel():
    """SETUP_URL por configurar, o endereço do painel depois, None se não se souber."""
    connection = HTTPConnection("127.0.0.1", 80, timeout=3)
    try:
        connection.request("GET", "/", headers={"Host": "localhost"})
        response = connection.getresponse()
        found = PANEL.match(response.headers.get("Location", ""))
        if found:
            return found[1]
        if response.status == 200 and b"<title>Configurar o Bindnet</title>" in response.read(8192):
            return SETUP_URL
        return None
    except (OSError, HTTPException):
        return None
    finally:
        connection.close()
