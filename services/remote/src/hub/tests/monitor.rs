use super::*;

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

#[tokio::test(start_paused = true)]
async fn an_external_display_session_needs_no_click() {
    let (mut a, mut b) = pair(("send", "receive")).await;
    a.change(|node| node.display = "send".into());
    let data = br#"{"width":1280,"height":720,"fps":30,"extend":true}"#.to_vec();
    let _ = a.events.send(Event::Frame { node: ID.into(), kind: crate::wire::frames::VIEW, data });
    settle().await;
    assert_eq!(a.grabbed().last(), Some(&Grab::Edges(vec![])));
    // Acabada a sessão, o monitor vai-se e a borda volta.
    a.change(|node| node.display.clear());
    settle().await;
    assert_eq!(a.grabbed().last(), Some(&Grab::Edges(vec![Side::Right])));
    b.did();
}
