use std::num::NonZeroU32;
use std::os::unix::net::UnixStream;
use std::pin::pin;
use std::time::Duration;

use anyhow::{Context, Result};
use ashpd::desktop::Session;
use ashpd::desktop::input_capture::{Activated, ActivatedBarrier, Barrier, Capabilities, CreateSessionOptions, InputCapture, ReleaseOptions, Zones};
use futures_util::{Stream, StreamExt};
use reis::ei::{self, button::ButtonState, keyboard::KeyState};
use reis::event::{DeviceCapability, EiEvent};
use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender};
use tokio::time::sleep;

use super::super::{Area, Grab, Input};
use crate::wire::frames::Side;

const SIDES: [Side; 4] = [Side::Left, Side::Right, Side::Top, Side::Bottom];
const RETRY: Duration = Duration::from_secs(5);

/// Captura até o canal de pedidos fechar. O sistema pergunta à pessoa na primeira borda.
pub async fn capture(mut requests: UnboundedReceiver<Grab>, inputs: UnboundedSender<Input>) {
    let mut edges = vec![];
    while let Some(request) = requests.recv().await {
        if let Grab::Edges(wanted) = request {
            edges = wanted;
        }
        while !edges.is_empty() {
            match serve(&mut requests, &inputs, &mut edges).await {
                Ok(()) => return,
                Err(problem) => {
                    let _ = inputs.send(Input::Deactivated);
                    let _ = inputs.send(Input::Problem(format!("Não é possível captar o rato e o teclado: {}", explain(&problem))));
                    // Uma recusa vale até a pessoa mudar alguma coisa: não se volta a perguntar.
                    if refused(&problem) {
                        break;
                    }
                    sleep(RETRY).await;
                }
            }
        }
    }
}

pub fn refused(problem: &anyhow::Error) -> bool {
    matches!(problem.downcast_ref(), Some(ashpd::Error::Response(_)))
}

pub fn explain(problem: &anyhow::Error) -> String {
    match problem.downcast_ref() {
        Some(ashpd::Error::Response(_)) => "a permissão foi recusada. Desligue e volte a ligar o controle para o sistema perguntar outra vez.".into(),
        Some(ashpd::Error::PortalNotFound(_)) => "este ambiente de trabalho não tem o portal necessário (GNOME 45+ ou KDE Plasma 6.1+).".into(),
        _ => format!("{problem:#}"),
    }
}

struct Grabber<'a> {
    portal: &'a InputCapture,
    session: Session<InputCapture>,
    active: Option<u32>,
    suspended: bool,
}

async fn serve(requests: &mut UnboundedReceiver<Grab>, inputs: &UnboundedSender<Input>, edges: &mut Vec<Side>) -> Result<()> {
    let portal = InputCapture::new().await?;
    let options = CreateSessionOptions::default().set_capabilities(Capabilities::Keyboard | Capabilities::Pointer);
    let (session, _) = portal.create_session(None, options).await?;
    let mut grabber = Grabber { portal: &portal, session, active: None, suspended: false };
    let mut activated = pin!(portal.receive_activated().await?);
    let mut deactivated = pin!(portal.receive_deactivated().await?);
    let mut disabled = pin!(portal.receive_disabled().await?);
    let mut zones_changed = pin!(portal.receive_zones_changed().await?);
    let context = ei::Context::new(UnixStream::from(grabber.portal.connect_to_eis(&grabber.session, Default::default()).await?))?;
    let (_connection, mut events) =
        context.handshake_tokio("Bindnet", ei::handshake::ContextType::Receiver).await.ok().context("o sistema não deu os eventos")?;
    grabber.arrange(edges, inputs).await?;
    let _ = inputs.send(Input::Problem(String::new()));
    loop {
        tokio::select! {
            // Os eventos primeiro: são eles que não podem esperar.
            biased;
            event = events.next() => match event {
                Some(Ok(EiEvent::SeatAdded(seat))) => {
                    seat.seat.bind_capabilities(DeviceCapability::Pointer | DeviceCapability::Keyboard | DeviceCapability::Scroll | DeviceCapability::Button);
                    context.flush()?;
                }
                Some(Ok(EiEvent::Disconnected(_))) | Some(Err(_)) | None => anyhow::bail!("o sistema fechou a captura"),
                Some(Ok(event)) => if let Some(input) = translate(event) { let _ = inputs.send(input); },
            },
            Some(signal) = activated.next() => grabber.activated(signal, inputs),
            Some(_) = deactivated.next() => if grabber.active.take().is_some() { let _ = inputs.send(Input::Deactivated); },
            Some(_) = next(&mut disabled) => {
                grabber.active = None;
                let _ = inputs.send(Input::Deactivated);
                grabber.arrange(edges, inputs).await?;
            }
            Some(_) = next(&mut zones_changed) => grabber.arrange(edges, inputs).await?,
            request = requests.recv() => match request {
                None => return Ok(()),
                Some(Grab::Edges(wanted)) => {
                    if wanted != *edges {
                        *edges = wanted;
                        grabber.arrange(edges, inputs).await?;
                    }
                }
                Some(Grab::Release(at)) => grabber.release(at).await?,
                Some(Grab::Suspend(on)) => grabber.suspend(on, edges).await?,
            },
        }
    }
}

async fn next<S: Stream + Unpin>(stream: &mut S) -> Option<S::Item> {
    stream.next().await
}

fn translate(event: EiEvent) -> Option<Input> {
    Some(match event {
        EiEvent::PointerMotion(motion) => Input::Motion(motion.dx, motion.dy),
        EiEvent::Button(button) => Input::Button(button.button as u16, button.state == ButtonState::Press),
        EiEvent::KeyboardKey(key) => Input::Key(key.key as u16, key.state == KeyState::Press),
        EiEvent::ScrollDiscrete(scroll) => Input::Scroll(scroll.discrete_dx, scroll.discrete_dy),
        // Um passo de roda são cerca de 15 píxeis de deslocamento contínuo.
        EiEvent::ScrollDelta(scroll) => Input::Scroll((scroll.dx * 8.0) as i32, (scroll.dy * 8.0) as i32),
        _ => return None,
    })
}

impl Grabber<'_> {
    /// Põe barreiras nas bordas exteriores; as que ficam entre dois ecrãs são recusadas pelo sistema.
    async fn arrange(&mut self, edges: &[Side], inputs: &UnboundedSender<Input>) -> Result<()> {
        let zones = self.portal.zones(&self.session, Default::default()).await?.response()?;
        if let Some(area) = Area::around(zones.regions().iter().map(|zone| Area {
            x: zone.x_offset() as f64,
            y: zone.y_offset() as f64,
            width: zone.width() as f64,
            height: zone.height() as f64,
        })) {
            let _ = inputs.send(Input::Screen(area));
        }
        self.portal.disable(&self.session, Default::default()).await?;
        let barriers = barriers(&zones, edges);
        self.portal.set_pointer_barriers(&self.session, &barriers, zones.zone_set(), Default::default()).await?.response()?;
        if !edges.is_empty() && !self.suspended {
            self.portal.enable(&self.session, Default::default()).await?;
        }
        Ok(())
    }

    fn activated(&mut self, signal: Activated, inputs: &UnboundedSender<Input>) {
        let Some(ActivatedBarrier::Barrier(id)) = signal.barrier_id() else { return };
        self.active = signal.activation_id();
        let (x, y) = signal.cursor_position().unwrap_or_default();
        let _ = inputs.send(Input::Activated { side: SIDES[id.get() as usize % 4], x: x.into(), y: y.into() });
    }

    async fn release(&mut self, at: Option<(f64, f64)>) -> Result<()> {
        if let Some(id) = self.active.take() {
            self.portal.release(&self.session, ReleaseOptions::default().set_activation_id(id).set_cursor_position(at)).await?;
        }
        Ok(())
    }

    async fn suspend(&mut self, on: bool, edges: &[Side]) -> Result<()> {
        if self.suspended == on {
            return Ok(());
        }
        self.suspended = on;
        if on {
            self.portal.disable(&self.session, Default::default()).await?;
        } else if !edges.is_empty() {
            self.portal.enable(&self.session, Default::default()).await?;
        }
        Ok(())
    }
}

/// O resto da divisão do número por 4 diz a borda.
fn barriers(zones: &Zones, edges: &[Side]) -> Vec<Barrier> {
    let mut found = vec![];
    for (n, zone) in zones.regions().iter().enumerate() {
        let (x, y, w, h) = (zone.x_offset(), zone.y_offset(), zone.width() as i32, zone.height() as i32);
        for &side in edges {
            let line = match side {
                Side::Left => (x, y, x, y + h - 1),
                Side::Right => (x + w, y, x + w, y + h - 1),
                Side::Top => (x, y, x + w - 1, y),
                Side::Bottom => (x, y + h, x + w - 1, y + h),
            };
            let id = NonZeroU32::new((n as u32 + 1) * 4 + side as u32).expect("nunca é zero");
            found.push(Barrier::new(id, line));
        }
    }
    found
}
