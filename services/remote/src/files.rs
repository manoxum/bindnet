//! Ficheiros deste programa: segredos do sistema e o que chega dos outros nós.
use std::fs::{File, OpenOptions};
use std::io::{Result, Seek, SeekFrom, Write};
use std::path::{Path, PathBuf};

use crate::bulk::Target;

/// Cria ou substitui um ficheiro que só esta pessoa pode ler.
#[cfg(target_os = "linux")]
pub fn write_private(path: &Path, data: &[u8]) -> Result<()> {
    let _ = std::fs::remove_file(path);
    private(path)?.write_all(data)
}

fn private(path: &Path) -> Result<File> {
    let mut options = OpenOptions::new();
    options.write(true).create_new(true);
    #[cfg(unix)]
    std::os::unix::fs::OpenOptionsExt::mode(&mut options, 0o600);
    options.open(path)
}

/// Um ficheiro a chegar. Fica na pasta de espera até a pessoa o aceitar no programa.
pub struct Spool {
    file: File,
    path: PathBuf,
    done: Option<Box<dyn FnOnce(PathBuf) + Send>>,
}

impl Spool {
    pub fn create(dir: &Path, size: u64, done: impl FnOnce(PathBuf) + Send + 'static) -> Result<Spool> {
        std::fs::create_dir_all(dir)?;
        let mut name = [0; 12];
        getrandom::fill(&mut name).map_err(std::io::Error::other)?;
        let name: String = name.iter().map(|byte| format!("{byte:02x}")).collect();
        let path = dir.join(name + ".part");
        let file = private(&path)?;
        file.set_len(size)?;
        Ok(Spool { file, path, done: Some(Box::new(done)) })
    }
}

impl Target for Spool {
    fn write_at(&mut self, data: &[u8], offset: u64) -> Result<()> {
        self.file.seek(SeekFrom::Start(offset))?;
        self.file.write_all(data)
    }

    fn finish(mut self: Box<Self>) -> Result<()> {
        let ready = self.path.with_extension("ready");
        std::fs::rename(&self.path, &ready)?;
        if let Some(done) = self.done.take() {
            done(ready);
        }
        Ok(())
    }
}

impl Drop for Spool {
    fn drop(&mut self) {
        // Depois de `finish` o nome já é outro e isto não apaga nada.
        let _ = std::fs::remove_file(&self.path);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn half_a_file_leaves_nothing_behind() {
        let dir = std::env::temp_dir().join(format!("bindnet-spool-{}", std::process::id()));
        let mut half = Spool::create(&dir, 4, |_| panic!("não acabou")).unwrap();
        half.write_at(b"ab", 0).unwrap();
        drop(half);
        assert_eq!(std::fs::read_dir(&dir).unwrap().count(), 0);

        let (send, ready) = std::sync::mpsc::channel();
        let mut whole = Box::new(Spool::create(&dir, 4, move |path| send.send(path).unwrap()).unwrap());
        whole.write_at(b"cd", 2).unwrap();
        whole.write_at(b"ab", 0).unwrap();
        whole.finish().unwrap();
        assert_eq!(std::fs::read(ready.recv().unwrap()).unwrap(), b"abcd");
        std::fs::remove_dir_all(dir).unwrap();
    }
}
