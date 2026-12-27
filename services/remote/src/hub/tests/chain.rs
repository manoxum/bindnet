//! Vários nós em fila: passa-se de um para o outro sem voltar aqui.
use tokio::io::duplex;

use super::*;

const FAR: &str = "ffeeddcc-bbaa-9988-7766-554433221100";

#[tokio::test(start_paused = true)]
async fn the_mouse_walks_from_node_to_node() {
    // este (0) <-> perto (1) <-> longe (2)
    let node = |id: &str, issuer, x| Node {
        id: id.into(),
        key: "07".repeat(32),
        name: id.into(),
        mode: if issuer { "send".into() } else { "receive".into() },
        enabled: issuer,
        x,
        issuer,
        ..Node::default()
    };
    let mut a = Computer::new(node(ID, true, 1), 2000.0).await;
    let mut near = Computer::new(node(ID, false, 0), 1000.0).await;
    let mut far = Computer::new(node(FAR, false, 0), 1000.0).await;
    let config = Config { name: "a".into(), dir: "/nonexistent".into(), nodes: vec![node(ID, true, 1), node(FAR, true, 2)], screens: Default::default() };
    let _ = a.events.send(Event::Ask(crate::ipc::Ask::Config(config)));
    connect(&a, &near).await;
    link(&a, &far).await;
    assert_eq!(a.grabbed().last(), Some(&Grab::Edges(vec![Side::Right])));

    a.input(Input::Activated { side: Side::Right, x: 2000.0, y: 500.0 });
    a.input(Input::Motion(2000.0, 0.0));
    settle().await;
    assert!(matches!(near.did()[..], [Act::Enter(Side::Left, _)]));
    assert!(matches!(far.did()[..], [Act::Enter(Side::Left, _)]));
    // De volta: longe -> perto -> este.
    a.input(Input::Motion(-2000.0, 0.0));
    a.input(Input::Motion(-2000.0, 0.0));
    settle().await;
    assert!(matches!(near.did()[..], [Act::Enter(Side::Right, _)]));
    assert!(matches!(a.grabbed()[..], [Grab::Release(Some(_))]));
}

async fn link(a: &Computer, b: &Computer) {
    let (near, far) = duplex(64 << 10);
    let mine = Node { id: b.node.id.clone(), issuer: true, ..b.node.clone() }.secret().unwrap();
    let theirs = b.node.secret().unwrap();
    let (dialed, accepted) = tokio::join!(conn::dial(Box::new(near), NETWORK, &mine), conn::accept(Box::new(far), |_| Some(theirs.clone())));
    let ((ar, aw), (br, bw, ..)) = (dialed.unwrap(), accepted.unwrap());
    let connected = |reader, writer, dialed| {
        let medium = Medium { kind: "network", name: "Cabo".into() };
        Event::Connected(Box::new(Connected { node: mine.id, reader, writer, medium, path: "q".into(), remote: "r".into(), dialed }))
    };
    let _ = (a.events.send(connected(ar, aw, true)), b.events.send(connected(br, bw, false)));
    settle().await;
}
