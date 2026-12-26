use std::time::Duration;

use tokio::io::duplex;
use tokio::sync::mpsc::{UnboundedReceiver, unbounded_channel};
use tokio::time::sleep;

use super::*;
use crate::clipboard::{COPIED, PASTED};
use crate::input::edge::Area;
use crate::ipc::Node;
use crate::link::Medium;
use crate::net::Connected;
use crate::wire::conn::{self, NETWORK};
use crate::wire::frames::Side;

/// Um computador inteiro, exceto o rato e o teclado verdadeiros.
struct Computer {
    events: UnboundedSender<Event>,
    acts: UnboundedReceiver<Act>,
    grabs: UnboundedReceiver<Grab>,
    node: Node,
}

const ID: &str = "00112233-4455-6677-8899-aabbccddeeff";

impl Computer {
    async fn new(node: Node, width: f64) -> Computer {
        let (events, waiting) = unbounded_channel();
        let (acts, did) = unbounded_channel();
        let (grab, grabs) = unbounded_channel();
        let host = Arc::new(Host::new("/nonexistent".into()));
        let config = Config { name: node.name.clone(), dir: "/nonexistent".into(), nodes: vec![node.clone()] };
        let viewer = Viewer::start(events::forward(&events, Event::Viewer)).await.unwrap();
        let mut hub = Hub::assemble(&config, events.clone(), System { host, acts, grab, wanted: watch::channel(None).0 }, viewer);
        (hub.size, hub.ready) = ((width as u32, 1000), true);
        hub.pilot.area = Some(Area { x: 0.0, y: 0.0, width, height: 1000.0 });
        hub.configure(config);
        tokio::spawn(hub.run(waiting));
        Computer { events, acts: did, grabs, node }
    }

    fn input(&self, input: Input) {
        let _ = self.events.send(Event::Input(input));
    }

    fn change(&mut self, change: impl FnOnce(&mut Node)) {
        change(&mut self.node);
        let config = Config { name: "x".into(), dir: "/nonexistent".into(), nodes: vec![self.node.clone()] };
        let _ = self.events.send(Event::Ask(crate::ipc::Ask::Config(config)));
    }

    fn did(&mut self) -> Vec<Act> {
        std::iter::from_fn(|| self.acts.try_recv().ok()).collect()
    }

    fn grabbed(&mut self) -> Vec<Grab> {
        std::iter::from_fn(|| self.grabs.try_recv().ok()).collect()
    }
}

/// `a` controla `b`, que fica à direita.
async fn pair(mode: (&str, &str)) -> (Computer, Computer) {
    let node =
        |mode: &str, issuer| Node { id: ID.into(), key: "07".repeat(32), name: "nó".into(), mode: mode.into(), issuer, clipboard: true, ..Node::default() };
    let a = Computer::new(Node { enabled: true, side: "right".into(), ..node(mode.0, true) }, 2000.0).await;
    let b = Computer::new(node(mode.1, false), 1000.0).await;
    connect(&a, &b).await;
    (a, b)
}

async fn connect(a: &Computer, b: &Computer) {
    let (near, far) = duplex(64 << 10);
    let (mine, theirs) = (a.node.secret().unwrap(), b.node.secret().unwrap());
    let (dialed, accepted) = tokio::join!(conn::dial(Box::new(near), NETWORK, &mine), conn::accept(Box::new(far), |_| Some(theirs.clone())));
    let ((ar, aw), (br, bw, ..)) = (dialed.unwrap(), accepted.unwrap());
    let link = |reader, writer, dialed| {
        let medium = Medium { kind: "network", name: "Cabo".into() };
        Event::Connected(Box::new(Connected { node: mine.id, reader, writer, medium, path: "p".into(), remote: "r".into(), dialed }))
    };
    let _ = (a.events.send(link(ar, aw, true)), b.events.send(link(br, bw, false)));
    settle().await;
}

async fn settle() {
    sleep(Duration::from_millis(50)).await;
}

#[tokio::test(start_paused = true)]
async fn the_mouse_crosses_works_and_returns() {
    COPIED.set("olá".into());
    let (mut a, mut b) = pair(("send", "receive")).await;
    assert_eq!(a.grabbed(), [Grab::Edges(vec![Side::Right])]);
    a.input(Input::Activated { side: Side::Right, x: 2000.0, y: 500.0 });
    a.input(Input::Motion(300.0, 10.0));
    a.input(Input::Key(29, true));
    settle().await;
    let did = b.did();
    assert!(matches!(did[0], Act::Enter(Side::Left, at) if (at - 0.5).abs() < 0.001), "{did:?}");
    assert_eq!(did[1..], [Act::Motion(300.0, 10.0), Act::Key(29, true)]);
    assert_eq!(b.grabbed(), [Grab::Suspend(true)]);
    assert_eq!(PASTED.with_borrow(Vec::clone), ["olá"]);

    // De volta: o Ctrl que ficou premido larga-se e o cursor reaparece à mesma altura.
    a.input(Input::Motion(-400.0, 90.0));
    settle().await;
    assert_eq!(b.did(), [Act::Key(29, false)]);
    let [Grab::Release(Some((x, y)))] = a.grabbed()[..] else { panic!() };
    assert!((x - 1997.0).abs() < 1.0 && (y - 600.0).abs() < 2.0, "{x} {y}");
    a.input(Input::Key(30, true));
    settle().await;
    assert_eq!(b.did(), []);
}

#[tokio::test(start_paused = true)]
async fn dragging_does_not_leave_and_the_shortcut_does() {
    let (mut a, mut b) = pair(("both", "both")).await;
    a.input(Input::Activated { side: Side::Right, x: 2000.0, y: 500.0 });
    a.input(Input::Button(272, true));
    a.input(Input::Motion(-100.0, 0.0));
    settle().await;
    let (grabbed, did) = (a.grabbed(), b.did());
    assert_eq!(did.last(), Some(&Act::Motion(-100.0, 0.0)), "{grabbed:?} {did:?}");
    for (code, down) in [(29, true), (56, true), (102, true)] {
        a.input(Input::Key(code, down));
    }
    settle().await;
    assert!(matches!(a.grabbed()[..], [Grab::Release(Some(_))]));
    // Tudo largado, e o Home do atalho nunca lá chegou.
    let did = b.did();
    assert!(did.contains(&Act::Button(272, false)) && did.contains(&Act::Key(29, false)) && !did.contains(&Act::Key(102, true)), "{did:?}");
}

#[tokio::test(start_paused = true)]
async fn switching_off_and_on_needs_no_one_else() {
    let (mut a, mut b) = pair(("send", "receive")).await;
    a.input(Input::Activated { side: Side::Right, x: 2000.0, y: 500.0 });
    a.input(Input::Key(30, true));
    settle().await;
    b.did();
    a.grabbed();
    a.change(|node| node.enabled = false);
    settle().await;
    let grabbed = a.grabbed();
    assert!(matches!(grabbed[..], [Grab::Release(Some(_)), Grab::Edges(ref none)] if none.is_empty()), "{grabbed:?}");
    assert_eq!(b.did(), [Act::Key(30, false)], "a tecla não pode ficar presa");
    a.change(|node| node.enabled = true);
    settle().await;
    assert_eq!(a.grabbed(), [Grab::Edges(vec![Side::Right])]);
}

#[tokio::test(start_paused = true)]
async fn the_agreement_decides_not_the_other_side() {
    // `b` só emite: mesmo que `a` insista, não mexe em nada nem lê o que está copiado.
    let (a, mut b) = pair(("both", "send")).await;
    let hub_a = a.events.clone();
    for input in [Input::Activated { side: Side::Right, x: 2000.0, y: 1.0 }, Input::Key(30, true)] {
        let _ = hub_a.send(Event::Input(input));
    }
    settle().await;
    assert_eq!(b.did(), []);

    // Acordo retirado: a ligação cai e o que estava premido larga-se.
    let (a, mut b) = pair(("send", "receive")).await;
    a.input(Input::Activated { side: Side::Right, x: 2000.0, y: 1.0 });
    a.input(Input::Key(30, true));
    settle().await;
    b.did();
    let _ = b.events.send(Event::Ask(crate::ipc::Ask::Config(Config { name: "b".into(), dir: "/nonexistent".into(), nodes: vec![] })));
    settle().await;
    assert_eq!(b.did(), [Act::Key(30, false)]);
    a.input(Input::Key(31, true));
    settle().await;
    assert_eq!(b.did(), []);
}

#[tokio::test(start_paused = true)]
async fn an_extra_monitor_keeps_the_mouse_here() {
    let (mut a, mut b) = pair(("send", "receive")).await;
    assert_eq!(a.grabbed(), [Grab::Edges(vec![Side::Right])]);
    let view = |kind, data: &str| Event::Frame { node: ID.into(), kind, data: data.as_bytes().to_vec() };
    a.change(|node| node.screen = true);
    let _ = a.events.send(view(crate::wire::frames::VIEW, r#"{"width":1280,"height":720,"fps":30,"extend":true}"#));
    // Antes de o clique existir, só o acordo com ecrã no sentido certo o permitiria.
    settle().await;
    assert_eq!(a.grabbed(), []);
    let _ = a.events.send(Event::Ask(crate::ipc::Ask::Extend { node: ID.into() }));
    let _ = a.events.send(view(crate::wire::frames::VIEW, r#"{"width":1280,"height":720,"fps":30,"extend":true}"#));
    settle().await;
    assert_eq!(a.grabbed(), [Grab::Edges(vec![])]);
    let _ = a.events.send(view(crate::wire::frames::VIEW_STOP, ""));
    settle().await;
    assert_eq!(a.grabbed(), [Grab::Edges(vec![Side::Right])]);
    b.did();
}

