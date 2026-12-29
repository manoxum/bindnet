#!/usr/bin/env python3
# Controlo da janela do AnyDesk (XWayland): captura e eventos sintéticos. Ver RETOMAR.md.
# Uso: control.py shot F.png | click X Y | dclick X Y | key win+r | text '...' | sleep S
import os, sys, time, glob
from Xlib import display, X, XK, protocol
from PIL import Image
os.environ.setdefault('XAUTHORITY', glob.glob(os.environ.get('XDG_RUNTIME_DIR', f'/run/user/{os.getuid()}') + '/.mutter-Xwaylandauth.*')[0])
d = display.Display(os.environ.get('DISPLAY', ':0')); root = d.screen().root
def find(w):
    for c in w.query_tree().children:
        if c.get_wm_class() == ('anydesk','Anydesk') and c.get_geometry().width > 500: return c
        r = find(c)
        if r: return r
win = d.create_resource_object('window', int(os.environ['RD_WIN'],0)) if os.environ.get('RD_WIN') else find(root)
g = win.get_geometry()
def shot(path, box=None):
    raw = win.get_image(0,0,g.width,g.height,X.ZPixmap,0xffffffff)
    im = Image.frombytes('RGB',(g.width,g.height),raw.data,'raw','BGRX')
    if box: im = im.crop(box); im = im.resize((im.width*2,im.height*2))
    im.save(path)
def ev(cls, **kw):
    c = win.translate_coords(root,0,0)
    base = dict(time=X.CurrentTime, root=root, window=win, child=X.NONE, root_x=0, root_y=0,
                event_x=0, event_y=0, state=0, same_screen=1)
    base.update(kw)
    win.send_event(cls(**base), propagate=True); d.sync()
def move(x,y,state=0):
    ev(protocol.event.MotionNotify, detail=0, event_x=x,event_y=y,root_x=x,root_y=y+37,state=state); time.sleep(0.05)
def click(x,y,button=1,n=1):
    ev(protocol.event.EnterNotify, mode=X.NotifyNormal, detail=X.NotifyNonlinear, event_x=x,event_y=y,root_x=x,root_y=y+37, same_screen=3) if False else None
    move(x,y)
    for _ in range(n):
        ev(protocol.event.ButtonPress, detail=button, event_x=x,event_y=y,root_x=x,root_y=y+37); time.sleep(0.08)
        ev(protocol.event.ButtonRelease, detail=button, event_x=x,event_y=y,root_x=x,root_y=y+37, state=256<<(button-1)); time.sleep(0.1)
def key(name, mods=()):
    MOD = {'shift':('Shift_L',1),'ctrl':('Control_L',4),'alt':('Alt_L',8),'win':('Super_L',64),'altgr':('ISO_Level3_Shift',128)}
    ks = XK.string_to_keysym(name)
    kc = d.keysym_to_keycode(ks); state=0
    if d.keycode_to_keysym(kc,0)!=ks and d.keycode_to_keysym(kc,1)==ks: mods=list(mods)+['shift']
    for m in mods:
        mk = d.keysym_to_keycode(XK.string_to_keysym(MOD[m][0]))
        ev(protocol.event.KeyPress, detail=mk, state=state); state|=MOD[m][1]; time.sleep(0.05)
    ev(protocol.event.KeyPress, detail=kc, state=state); time.sleep(0.04)
    ev(protocol.event.KeyRelease, detail=kc, state=state); time.sleep(0.04)
    for m in reversed(list(mods)):
        mk = d.keysym_to_keycode(XK.string_to_keysym(MOD[m][0]))
        ev(protocol.event.KeyRelease, detail=mk, state=state); state&=~MOD[m][1]; time.sleep(0.05)
NAMES={' ':'space','.':'period','\\':'backslash','/':'slash',':':'colon','-':'minus','_':'underscore','>':'greater','<':'less','|':'bar','"':'quotedbl',"'":'apostrophe','=':'equal','&':'ampersand','%':'percent','(':'parenleft',')':'parenright',',':'comma',';':'semicolon','*':'asterisk','+':'plus','$':'dollar','!':'exclam','?':'question','@':'at','#':'numbersign','[':'bracketleft',']':'bracketright','{':'braceleft','}':'braceright','^':'asciicircum','~':'asciitilde'}
def text(s):
    for ch in s: key(NAMES.get(ch,ch)); time.sleep(0.03)
if __name__=='__main__':
    import subprocess; subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)),'activate.py'), str(win.id)]); time.sleep(0.8)
    a = sys.argv[1:]
    while a:
        op = a.pop(0)
        if op=='shot': shot(a.pop(0))
        elif op=='crop': p=a.pop(0); shot(p, tuple(int(v) for v in a.pop(0).split(',')))
        elif op in ('click','dclick','rclick'):
            x,y=int(a.pop(0)),int(a.pop(0)); click(x,y,3 if op=='rclick' else 1,2 if op=='dclick' else 1)
        elif op=='key':
            parts=a.pop(0).split('+'); key(parts[-1], parts[:-1])
        elif op=='text': text(a.pop(0))
        elif op=='sleep': time.sleep(float(a.pop(0)))
