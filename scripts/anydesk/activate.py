# Traz a janela indicada para a frente (pede ao gestor de janelas).
import sys, glob, os
from Xlib import display, X, protocol
os.environ.setdefault('XAUTHORITY', glob.glob(os.environ.get('XDG_RUNTIME_DIR', f'/run/user/{os.getuid()}') + '/.mutter-Xwaylandauth.*')[0])
d = display.Display(os.environ.get('DISPLAY', ':0')); root = d.screen().root
w = d.create_resource_object('window', int(sys.argv[1], 0))
ev = protocol.event.ClientMessage(window=w, client_type=d.intern_atom('_NET_ACTIVE_WINDOW'), data=(32, [2, X.CurrentTime, 0, 0, 0]))
root.send_event(ev, event_mask=X.SubstructureRedirectMask | X.SubstructureNotifyMask); d.sync()
