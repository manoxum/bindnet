// Janela do Bindnet no macOS: Cocoa e WKWebView.
ObjC.import('Cocoa');
ObjC.import('WebKit');
function run() {
  const url = ObjC.unwrap($.NSProcessInfo.processInfo.environment.objectForKey('BINDNET_URL'));
  const app = $.NSApplication.sharedApplication;
  app.setActivationPolicy($.NSApplicationActivationPolicyRegular);
  ObjC.registerSubclass({
    name: 'BindnetWindowDelegate', protocols: ['NSWindowDelegate'],
    methods: { 'windowWillClose:': { types: ['void', ['id']], implementation: () => app.terminate(null) } },
  });
  // Copiar e colar precisam de um menu Editar.
  const bar = $.NSMenu.alloc.init, holder = $.NSMenuItem.alloc.init, edit = $.NSMenu.alloc.initWithTitle('Edit');
  for (const [title, action, key] of [['Undo', 'undo:', 'z'], ['Cut', 'cut:', 'x'], ['Copy', 'copy:', 'c'], ['Paste', 'paste:', 'v'], ['Select All', 'selectAll:', 'a'], ['Quit', 'terminate:', 'q']]) {
    edit.addItemWithTitleActionKeyEquivalent(title, action, key);
  }
  holder.submenu = edit; bar.addItem(holder); app.mainMenu = bar;
  const frame = $.NSMakeRect(0, 0, 460, 760);
  const window = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer(frame, 15, $.NSBackingStoreBuffered, false);
  const view = $.WKWebView.alloc.initWithFrameConfiguration(frame, $.WKWebViewConfiguration.alloc.init);
  const delegate = $.BindnetWindowDelegate.alloc.init;
  window.delegate = delegate;
  window.title = 'Bindnet';
  window.contentView = view;
  view.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(url)));
  window.center;
  window.makeKeyAndOrderFront(null);
  app.activateIgnoringOtherApps(true);
  app.run;
}
