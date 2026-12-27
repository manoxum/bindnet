use std::sync::Arc;
use std::time::Duration;

use tokio::sync::mpsc::{UnboundedReceiver, unbounded_channel};
use tokio::time::{Instant, sleep};

use super::{Media, record, share, viewer};
use crate::input::Host;
use crate::link::Set;
use crate::wire::frames::{self, AUDIO, Side, VIDEO, VIEW_INFO};
use crate::wire::messages::{ViewInfo, ViewRequest, encode};

/// Débitos em kbit/s, do melhor para o que passa em redes fracas. Texto a deslizar em
/// 1080p só fica legível perto dos 20 000.
const RATES: [u32; 5] = [20000, 10000, 5000, 2500, 1000];
/// Duas falhas neste intervalo: a rede não aguenta esta qualidade.
const STRUGGLING: Duration = Duration::from_secs(6);
/// Com a rede estável este tempo, experimenta-se a qualidade acima; dobra se não resultar.
const STEADY: Duration = Duration::from_secs(30);
const MAX_STEADY: Duration = Duration::from_secs(480);
/// Tempo para a fila escoar antes de recomeçar.
const DRAIN: Duration = Duration::from_millis(150);

/// Mostra este computador a um nó. Se a rede não acompanha, recomeça por uma imagem completa,
/// com menos qualidade se voltar a falhar, em vez de acumular atraso.
pub async fn stream(host: Arc<Host>, request: ViewRequest, side: Option<Side>, links: Arc<Set>) {
    let mut quality = Quality::default();
    // O monitor extra vive tanto como este pedido: mudar de qualidade não o recria.
    let extension = match request.extend {
        false => None,
        true => match host.extension().await {
            Ok(extension) => Some(extension.beside(side)),
            Err(problem) => {
                links.send(VIEW_INFO, info(Media::Problem(format!("{problem:#}"))));
                return;
            }
        },
    };
    loop {
        let (output, media) = unbounded_channel();
        let rate = RATES[quality.step];
        tokio::select! {
            finished = send(media, &links, backlog(rate)) => if finished { return },
            _ = share(host.clone(), request, rate, output, extension.as_ref()) => return,
            _ = sleep(quality.steady), if quality.step > 0 => {
                quality.climb();
                continue;
            }
        }
        quality.fail();
        sleep(DRAIN).await;
    }
}

/// Imagem à espera de sair: mais do que um quarto de segundo é atraso que se vê.
fn backlog(rate: u32) -> usize {
    (rate as usize * 1000 / 8 / 4).max(256 << 10)
}

struct Quality {
    step: usize,
    steady: Duration,
    failed: Option<Instant>,
    climbed: Option<Instant>,
}

impl Default for Quality {
    fn default() -> Self {
        Quality { step: 0, steady: STEADY, failed: None, climbed: None }
    }
}

impl Quality {
    fn climb(&mut self) {
        self.step -= 1;
        self.climbed = Some(Instant::now());
    }

    fn fail(&mut self) {
        let recent = |at: Option<Instant>| at.is_some_and(|at| at.elapsed() < STRUGGLING);
        if recent(self.climbed) {
            self.steady = (self.steady * 2).min(MAX_STEADY);
        }
        if recent(self.failed) || recent(self.climbed) {
            self.step = (self.step + 1).min(RATES.len() - 1);
        }
        self.failed = Some(Instant::now());
    }
}

/// `false` se a rede deixou de acompanhar: sem uma imagem, as seguintes não se percebem.
async fn send(mut media: UnboundedReceiver<Media>, links: &Set, backlog: usize) -> bool {
    while let Some(media) = media.recv().await {
        let Some(link) = links.control() else { continue };
        match media {
            Media::Video { key, micros, data } => {
                if !link.send_media(VIDEO, frames::video(key, micros, &data), backlog) {
                    return false;
                }
            }
            Media::Audio { micros, data } => drop(link.send_media(AUDIO, frames::audio(micros, &data), backlog)),
            media => drop(links.send(VIEW_INFO, info(media))),
        }
    }
    true
}

fn info(media: Media) -> Vec<u8> {
    encode(&match media {
        Media::Info { width, height } => ViewInfo { width, height, error: String::new() },
        Media::Problem(error) => ViewInfo { error, ..ViewInfo::default() },
        _ => ViewInfo::default(),
    })
}

/// Mostra um celular ligado por adb numa janela deste computador.
pub async fn show_phone(serial: String, request: ViewRequest, window: viewer::Screen) {
    let (output, mut media) = unbounded_channel();
    let show = async {
        while let Some(media) = media.recv().await {
            match media {
                Media::Video { key, micros, data } => window.send(VIDEO, &frames::video(key, micros, &data)),
                Media::Audio { micros, data } => window.send(AUDIO, &frames::audio(micros, &data)),
                media => window.send(VIEW_INFO, &info(media)),
            }
        }
    };
    tokio::join!(record(serial, request, output), show);
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test(start_paused = true)]
    async fn quality_drops_and_recovers() {
        let mut quality = Quality::default();
        quality.fail();
        assert_eq!(quality.step, 0, "uma falha isolada não baixa a qualidade");
        sleep(Duration::from_secs(1)).await;
        quality.fail();
        assert_eq!(quality.step, 1);
        sleep(STEADY).await;
        quality.climb();
        assert_eq!(quality.step, 0);
        // Não aguentou: volta abaixo logo e espera mais antes de voltar a tentar.
        quality.fail();
        assert_eq!((quality.step, quality.steady), (1, STEADY * 2));
    }
}
