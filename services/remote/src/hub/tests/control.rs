use super::*;
use crate::clipboard::{COPIED, PASTED};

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
    let _ =
        b.events.send(Event::Ask(crate::ipc::Ask::Config(Config { name: "b".into(), dir: "/nonexistent".into(), nodes: vec![], screens: Default::default() })));
    settle().await;
    assert_eq!(b.did(), [Act::Key(30, false)]);
    a.input(Input::Key(31, true));
    settle().await;
    assert_eq!(b.did(), []);
}
