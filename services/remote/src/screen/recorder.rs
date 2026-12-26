use std::time::Duration;

use anyhow::{Context, Result};
use tokio::io::AsyncReadExt;
use tokio::time::{Instant, interval, sleep, timeout};

use super::{Media, Output, nal::Splitter};
use crate::phone::adb;
use crate::wire::messages::ViewRequest;

/// Débitos em bit/s, do melhor para o que qualquer aparelho aceita.
const RATES: [&str; 3] = ["12000000", "8000000", "6000000"];
/// Em movimento, a imagem seguinte marca o fim da anterior; só este silêncio a dá por inteira.
/// O USB pára a meio das grandes (medido: até 40 ms): menos do que isto cortava-as e o ecrã
/// enchia-se de blocos.
const QUIET: Duration = Duration::from_millis(70);
/// Sessões seguidas sem uma única imagem antes de baixar o débito: uma só costuma ser a
/// gravação anterior que o celular ainda não largou.
const EMPTY_SESSIONS: u8 = 3;

/// Mostra o ecrã de um celular. O Android para ao fim de três minutos e não acompanha a
/// rotação: em ambos os casos recomeça-se.
pub async fn record(serial: String, request: ViewRequest, output: Output) {
    let started = Instant::now();
    // Com «:» o adb vai por Wi-Fi, que não aguenta o débito do cabo.
    let mut rate = usize::from(serial.contains(':'));
    let mut empty = 0;
    while !output.is_closed() {
        let since = Instant::now();
        match session(&serial, request, RATES[rate], &output, started).await {
            Ok(true) => empty = 0,
            Ok(false) if empty + 1 < EMPTY_SESSIONS => empty += 1,
            // Nem uma imagem, várias vezes: o codificador deste aparelho não quer este débito.
            Ok(false) if rate + 1 < RATES.len() => {
                (rate, empty) = (rate + 1, 0);
                continue;
            }
            Ok(false) => drop(output.send(Media::Problem("o celular não deixou gravar o ecrã; pode já haver outra gravação".into()))),
            Err(problem) => drop(output.send(Media::Problem(format!("{problem:#}")))),
        }
        if since.elapsed() < Duration::from_secs(2) {
            sleep(Duration::from_secs(2)).await;
        }
    }
}

/// `false` se acabou sem ter mostrado nada.
async fn session(serial: &str, request: ViewRequest, rate: &str, output: &Output, started: Instant) -> Result<bool> {
    let screen = adb::screen(serial).await?;
    let (width, height, turns) = screen;
    let (width, height) = if turns % 2 == 1 { (height, width) } else { (width, height) };
    let scale = f64::from(request.width.clamp(320, 1920)) / f64::from(width.max(height));
    let fit = |side: u32| ((f64::from(side) * scale.min(1.0)) as u32) & !15;
    let size = format!("{}x{}", fit(width), fit(height));
    let _ = output.send(Media::Info { width: fit(width), height: fit(height) });
    let mut recorder = adb::on(serial, &["exec-out", "screenrecord", "--output-format=h264", "--bit-rate", rate, "--size", &size, "-"]).spawn()?;
    let mut video = recorder.stdout.take().context("sem saída")?;
    let (mut splitter, mut buffer) = (Splitter::default(), vec![0; 64 << 10]);
    let mut shown = false;
    let mut turned = interval(Duration::from_secs(2));
    loop {
        let pictures = tokio::select! {
            read = timeout(QUIET, video.read(&mut buffer)) => match read {
                Ok(Ok(0)) | Ok(Err(_)) => return Ok(shown),
                Ok(Ok(size)) => splitter.push(&buffer[..size]),
                Err(_) => match splitter.flush() {
                    Some(picture) => vec![picture],
                    None => {
                        // Ecrã parado: espera sem gastar processador.
                        let size = tokio::select! {
                            read = video.read(&mut buffer) => read?,
                            _ = turned.tick() => {
                                if adb::screen(serial).await? != screen { return Ok(true) }
                                continue;
                            }
                        };
                        if size == 0 { return Ok(shown) }
                        splitter.push(&buffer[..size])
                    }
                },
            },
            _ = turned.tick() => {
                if adb::screen(serial).await? != screen { return Ok(true) }
                continue;
            }
        };
        for (key, data) in pictures {
            shown = true;
            output.send(Media::Video { key, micros: started.elapsed().as_micros() as u64, data })?;
        }
    }
}
