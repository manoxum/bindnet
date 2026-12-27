//! Os monitores deste computador na grelha: onde o rato os deixa e onde o sistema os põe.
use super::{Event, Hub};
use crate::input::{self, edge::Area, grid::HOME};

impl Hub {
    /// O sistema mudou de ecrãs: volta a lê-los.
    pub fn refresh_monitors(&self) {
        let events = self.events.clone();
        tokio::spawn(async move { events.send(Event::Monitors(input::monitors().await)) });
    }

    /// Diz ao piloto onde está cada monitor e, se foram arrumados no painel, aplica-o.
    pub fn lay_out(&mut self) {
        let separate = self.monitors.len() > 1 && !self.cells.is_empty();
        self.pilot.home = self
            .monitors
            .iter()
            .filter(|_| separate)
            .map(|monitor| {
                let cell = self.cells.get(&monitor.name).map_or(HOME, |spot| (spot.x, spot.y));
                let area = Area { x: monitor.x.into(), y: monitor.y.into(), width: monitor.width.into(), height: monitor.height.into() };
                (cell, area)
            })
            .collect();
        if separate {
            let cells = self.cells.clone();
            tokio::spawn(async move {
                if let Err(problem) = input::apply_layout(cells).await {
                    eprintln!("os ecrãs ficaram como o sistema os tinha: {problem:#}");
                }
            });
        }
    }
}
