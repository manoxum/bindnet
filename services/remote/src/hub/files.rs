use std::path::{Path, PathBuf};
use std::sync::Arc;
use std::time::{Duration, Instant};

use super::{Hub, peer::Task};
use crate::bulk::{Lost, Receiver, Target};
use crate::files::Spool;
use crate::ipc::{Node, Tell, tell};
use crate::link::Set;

/// Os mesmos limites da caixa de entrada do programa.
const MAX_SIZE: u64 = 128 << 20;
const MAX_WAITING: usize = 20;
const REPORT_EVERY: Duration = Duration::from_millis(200);

/// Recebe para uma pasta de espera: quem decide se o ficheiro fica é a pessoa, no programa.
pub fn receiver(node: &Node, dir: &Path, links: Arc<Set>) -> Receiver {
    let (dir, node) = (dir.join("remote-inbox"), node.id.clone());
    let open = move |name: &str, size: u64| {
        if size > MAX_SIZE {
            return Err("o ficheiro passa do limite de 128 MB".to_string());
        }
        if size == 0 {
            return Err("o ficheiro está vazio".to_string());
        }
        if std::fs::read_dir(&dir).map_or(0, |files| files.count()) >= MAX_WAITING {
            return Err("o outro computador tem demasiados ficheiros por aceitar".to_string());
        }
        // Só o nome: um caminho não pode escolher a pasta.
        let name: String = name.rsplit(['/', '\\']).next().unwrap_or_default().chars().filter(|c| !c.is_control()).take(200).collect();
        let node = node.clone();
        let done = move |path: PathBuf| tell(&Tell::Received { node: &node, name: &name, path, size });
        Spool::create(&dir, size, done)
            .map(|spool| Box::new(spool) as Box<dyn Target>)
            .map_err(|_| "o outro computador não conseguiu guardar o ficheiro".into())
    };
    Receiver::new(links, Box::new(open))
}

fn failed(id: &str, error: String, offline: bool) {
    tell(&Tell::Transfer { id, sent: 0, done: true, error, offline });
}

impl Hub {
    pub fn send_file(&mut self, id: String, node: &str, path: PathBuf, name: String) {
        let Some(peer) = self.peers.get_mut(node).filter(|peer| peer.connected() && !peer.node.mobile) else {
            return failed(&id, "o outro nó não está ligado".into(), true);
        };
        let (sender, key) = (peer.sender.clone(), id.clone());
        let work = async move {
            let report = |sent, done, error, offline| tell(&Tell::Transfer { id: &id, sent, done, error, offline });
            let mut file = match tokio::fs::File::open(&path).await {
                Ok(file) => file,
                Err(problem) => return report(0, true, format!("não foi possível ler o ficheiro: {problem}"), false),
            };
            let size = file.metadata().await.map_or(0, |data| data.len());
            let last = std::sync::Mutex::new(Instant::now());
            let moved = |sent| {
                let mut last = last.lock().unwrap();
                if last.elapsed() >= REPORT_EVERY {
                    *last = Instant::now();
                    report(sent, false, String::new(), false);
                }
            };
            match sender.send(&mut file, &name, size, moved).await {
                Ok(()) => report(size, true, String::new(), false),
                Err(problem) => report(0, true, format!("{problem:#}"), problem.is::<Lost>()),
            }
        };
        peer.sending.insert(key, Task::spawn(work));
    }

    pub fn cancel_file(&mut self, id: &str) {
        for peer in self.peers.values_mut() {
            if peer.sending.remove(id).is_some() {
                failed(id, "cancelado".into(), false);
            }
        }
    }
}
