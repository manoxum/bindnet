use tokio::time::Instant;

/// O Android acelera o rato: esta conta segue o cursor verdadeiro para se saber quando ele
/// chega à borda. Os valores são os do próprio Android (até 3 vezes entre 500 e 3000 px/s).
pub struct Gain {
    last: Instant,
    speed: f64,
}

impl Gain {
    pub fn new() -> Gain {
        Gain { last: Instant::now(), speed: 0.0 }
    }

    pub fn apply(&mut self, dx: f64, dy: f64) -> (f64, f64) {
        let took = self.last.elapsed().as_secs_f64().max(0.001);
        self.last = Instant::now();
        // Uma pausa apaga o embalo.
        let weight = (took / 0.03).clamp(0.2, 1.0);
        self.speed += (dx.hypot(dy) / took - self.speed) * weight;
        let gain = 1.0 + 2.0 * ((self.speed - 500.0) / 2500.0).clamp(0.0, 1.0);
        (dx * gain, dy * gain)
    }
}
