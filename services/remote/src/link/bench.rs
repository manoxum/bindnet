//! Bancada de latência: devolve cada MOTION a quem o enviou, pelo mesmo caminho do
//! programa (cifra, fila, leitor e escritor). Não toca no rato nem no ecrã.
//!
//! `cargo test --release echo_bench -- --ignored --nocapture`, com `adb reverse tcp:18999
//! tcp:18999` e um cliente que use a chave [2; 32] e o acordo [1; 16].
use tokio::net::TcpListener;

use super::{Link, Medium};
use crate::net::listener::tune;
use crate::wire::conn::{self, Secret};
use crate::wire::frames::MOTION;

#[tokio::test]
#[ignore = "bancada manual: fica à espera de um cliente"]
async fn echo_bench() {
    let listener = TcpListener::bind("127.0.0.1:18999").await.unwrap();
    let secret = Secret { id: [1; 16], key: [2; 32], issuer: false };
    loop {
        let (stream, _) = listener.accept().await.unwrap();
        tune(&stream);
        let (reader, writer, ..) = conn::accept(Box::new(stream), |_| Some(secret.clone())).await.unwrap();
        // O programa apresenta-se logo; o cliente espera por isso.
        let link = Link::new(Medium { kind: "network", name: "bancada".into() }, "bancada".into(), "bancada".into(), false);
        link.send(crate::wire::frames::HELLO, br#"{"name":"bancada","os":"linux","width":1,"height":1,"accepts":false}"#.to_vec());
        let echo = link.clone();
        link.run(reader, writer, move |kind, data| {
            if kind == MOTION {
                echo.send(kind, data);
            }
        })
        .await;
    }
}

/// Quanto custa o programa sem cabo nenhum: os dois lados neste computador.
#[tokio::test]
#[ignore = "bancada manual: imprime tempos"]
async fn loopback_bench() {
    let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let address = listener.local_addr().unwrap();
    let secret = |issuer| Secret { id: [1; 16], key: [2; 32], issuer };
    let (mine, theirs) = (secret(true), secret(false));
    let server = async {
        let (stream, _) = listener.accept().await.unwrap();
        tune(&stream);
        conn::accept(Box::new(stream), |_| Some(theirs.clone())).await.unwrap()
    };
    let client = async {
        let stream = tokio::net::TcpStream::connect(address).await.unwrap();
        tune(&stream);
        conn::dial(Box::new(stream), conn::NETWORK, &mine).await.unwrap()
    };
    let ((reader, writer, ..), (mut back, mut send)) = tokio::join!(server, client);
    let link = Link::new(Medium { kind: "network", name: "bancada".into() }, "bancada".into(), "bancada".into(), false);
    let echo = link.clone();
    tokio::spawn(async move { link.run(reader, writer, move |kind, data| echo.send(kind, data)).await });
    for gap in [0, 8] {
        let mut took = vec![];
        while took.len() < 500 {
            tokio::time::sleep(std::time::Duration::from_millis(gap)).await;
            let start = std::time::Instant::now();
            send.write(MOTION, &[0; 8]).await.unwrap();
            while back.read().await.unwrap().0 != MOTION {}
            took.push(start.elapsed().as_secs_f64() * 1000.0);
        }
        took.sort_by(f64::total_cmp);
        println!("sem cabo, intervalo {gap} ms: mediana {:.3} ms, p95 {:.3} ms", took[250], took[475]);
    }
}
