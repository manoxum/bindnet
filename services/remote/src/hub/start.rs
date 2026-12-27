//! Liga o centro ao sistema deste computador.
use std::collections::BTreeMap;
use std::sync::Arc;

use tokio::sync::mpsc::{UnboundedSender, unbounded_channel};
use tokio::sync::watch;
use tokio::time::Instant;

use super::{Event, Hub, Problems, System, events, links};
use crate::input::{self, Grab, Host, Input};
use crate::ipc::{Config, Status};
use crate::net::listener::{self, Secrets};
use crate::screen::viewer::Viewer;

use super::pilot::Pilot;

impl Hub {
    /// Liga o centro ao rato, ao teclado e às redes deste computador.
    pub async fn start(first: Config, events: UnboundedSender<Event>) -> anyhow::Result<Hub> {
        let host = Arc::new(Host::new(first.dir.clone()));
        let (acts, waiting) = unbounded_channel();
        tokio::spawn(input::inject(host.clone(), waiting, events::forward(&events, host_event)));
        let (grab, requests) = unbounded_channel::<Grab>();
        // Os eventos do sistema não podem mudar de fio.
        tokio::task::spawn_local(input::capture(requests, events::forward(&events, Event::Input)));
        let (wanted, wishes) = watch::channel(None);
        tokio::spawn(links::keep_host_open(host.clone(), wishes, events.clone()));
        let viewer = Viewer::start(events::forward(&events, Event::Viewer)).await?;
        let mut hub = Hub::assemble(&first, events, System { host, acts, grab, wanted }, viewer);
        hub.size = input::screen_size().await.unwrap_or_default();
        hub.monitors = input::monitors().await;
        hub.listen().await;
        hub.configure(first);
        Ok(hub)
    }

    pub(super) fn assemble(first: &Config, events: UnboundedSender<Event>, system: System, viewer: Viewer) -> Hub {
        Hub {
            events,
            name: first.name.clone(),
            dir: first.dir.clone(),
            peers: BTreeMap::new(),
            secrets: Secrets::default(),
            host: system.host,
            acts: system.acts,
            wanted: system.wanted,
            pilot: Pilot::new(system.grab),
            viewer,
            devices: vec![],
            watching_adb: false,
            pending_monitor: None,
            size: (0, 0),
            monitors: vec![],
            cells: Default::default(),
            ready: false,
            bluetooth: String::new(),
            problems: Problems::default(),
            told: Status::default(),
            told_at: Instant::now(),
        }
    }

    async fn listen(&mut self) {
        let events = self.events.clone();
        let connected = move |link| drop(events.send(Event::Connected(Box::new(link))));
        match listener::bind() {
            Ok(socket) => drop(tokio::spawn(listener::serve(socket, self.secrets.clone(), connected.clone()))),
            Err(problem) => self.problems.network = format!("Os outros nós não conseguem ligar-se a este: {problem:#}"),
        }
        #[cfg(target_os = "linux")]
        {
            self.bluetooth = crate::net::bluetooth::own_address().await;
            tokio::spawn(crate::net::bluetooth::serve(self.secrets.clone(), connected));
        }
    }
}

fn host_event(input: Input) -> Event {
    let problem = if let Input::Problem(text) = input { text } else { String::new() };
    Event::Host { ready: problem.is_empty(), problem }
}
