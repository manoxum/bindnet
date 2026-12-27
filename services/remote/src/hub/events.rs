use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender, unbounded_channel};
use tokio::time::{Duration, interval};

use super::Hub;
use crate::input::Input;
use crate::ipc::Ask;
use crate::net::Connected;
use crate::phone::{Device, Screen};
use crate::screen::viewer;

pub enum Event {
    /// Os monitores deste computador, lidos de novo.
    Monitors(Vec<crate::wire::messages::Monitor>),
    Ask(Ask),
    Connected(Box<Connected>),
    /// O primeiro canal, ou o último, mudou alguma coisa.
    Closed(String),
    Frame {
        node: String,
        kind: u8,
        data: Vec<u8>,
    },
    Input(Input),
    /// Se este computador pode ser controlado agora, ou o que falta.
    Host {
        ready: bool,
        problem: String,
    },
    Devices(Vec<Device>),
    Phone {
        node: String,
        screen: Screen,
    },
    Viewer(viewer::Event),
    /// Texto copiado neste computador, para um nó.
    Copied {
        node: String,
        text: String,
    },
}

/// Canal que embrulha o que recebe num acontecimento.
pub fn forward<T: Send + 'static>(events: &UnboundedSender<Event>, wrap: impl Fn(T) -> Event + Send + 'static) -> UnboundedSender<T> {
    let (send, mut receive) = unbounded_channel();
    let events = events.clone();
    tokio::spawn(async move {
        while let Some(value) = receive.recv().await {
            if events.send(wrap(value)).is_err() {
                return;
            }
        }
    });
    send
}

impl Hub {
    /// Corre até o programa que o lançou fechar.
    pub async fn run(mut self, mut events: UnboundedReceiver<Event>) {
        let mut ticks = interval(Duration::from_secs(1));
        loop {
            tokio::select! {
                biased;
                event = events.recv() => match event {
                    Some(event) => self.handle(event),
                    None => return,
                },
                _ = ticks.tick() => self.tick(),
            }
        }
    }

    pub fn handle(&mut self, event: Event) {
        match event {
            Event::Frame { node, kind, data } => self.frame(&node, kind, data),
            Event::Input(input) => self.input(input),
            Event::Ask(Ask::Config(config)) => self.configure(config),
            Event::Ask(Ask::Send { id, node, path, name }) => self.send_file(id, &node, path, name),
            Event::Ask(Ask::Cancel { id }) => self.cancel_file(&id),
            Event::Ask(Ask::Extend { node }) => self.offer_monitor(&node),
            Event::Connected(link) => self.connect(*link),
            Event::Closed(node) => self.closed(&node),
            Event::Host { ready, problem } => {
                (self.ready, self.problems.host) = (ready, problem);
                self.arrange();
            }
            Event::Devices(devices) => {
                self.devices = devices;
                self.arrange();
            }
            Event::Phone { node, screen } => {
                if let Some(peer) = self.peers.get_mut(&node) {
                    peer.phone_screen = screen;
                }
                if screen.is_none() {
                    self.pilot.forget(&node);
                }
                self.arrange();
            }
            Event::Monitors(found) => {
                self.monitors = found;
                self.lay_out();
                self.arrange();
            }
            Event::Viewer(event) => self.window(event),
            Event::Copied { node, text } => self.offer_clipboard(&node, text),
        }
    }

    fn input(&mut self, input: Input) {
        match input {
            Input::Problem(problem) => self.problems.capture = problem,
            Input::Screen(area) => {
                self.size = (area.width as u32, area.height as u32);
                self.pilot.area = Some(area);
                self.refresh_monitors();
            }
            input => {
                let before = self.pilot.target();
                self.pilot.handle(input, &mut self.peers);
                let now = self.pilot.target();
                if before != now {
                    self.crossed(before, now);
                }
                return;
            }
        }
        self.tell(false);
    }
}
