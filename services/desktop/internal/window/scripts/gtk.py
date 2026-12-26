# Janela do Bindnet no Linux: GTK 4 e WebKitGTK 6. Sai com 3 se não estiverem instalados.
import os
import sys

try:
    import gi

    gi.require_version("Gtk", "4.0")
    gi.require_version("WebKit", "6.0")
    from gi.repository import Gio, GLib, Gtk, WebKit
except (ImportError, ValueError):
    sys.exit(3)

GLib.set_prgname("com.bindnet.Desktop")
if not Gtk.init_check():
    sys.exit(3)

# O GTK sem libadwaita não segue sozinho a preferência escura do ambiente.
source = Gio.SettingsSchemaSource.get_default()
schema = source.lookup("org.gnome.desktop.interface", True) if source else None
if schema and schema.has_key("color-scheme"):
    dark = Gio.Settings.new("org.gnome.desktop.interface").get_string("color-scheme") == "prefer-dark"
    Gtk.Settings.get_default().set_property("gtk-application-prefer-dark-theme", dark)

loop = GLib.MainLoop()
window = Gtk.Window(title="Bindnet", default_width=460, default_height=760)
window.set_size_request(360, 480)
view = WebKit.WebView(network_session=WebKit.NetworkSession.new_ephemeral())
view.load_uri(os.environ["BINDNET_URL"])
window.set_child(view)
window.connect("close-request", lambda *_: loop.quit())
window.present()
loop.run()
