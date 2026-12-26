//! Área de transferência em texto.
#[cfg(test)]
pub use fake::{COPIED, PASTED, read, write};
#[cfg(all(target_os = "linux", not(test)))]
pub use linux::{read, write};
#[cfg(windows)]
#[cfg(not(test))]
pub use windows::{read, write};

#[cfg(target_os = "linux")]
#[cfg_attr(test, allow(dead_code))]
pub mod linux;
#[cfg(windows)]
#[cfg_attr(test, allow(dead_code))]
mod windows;

/// macOS.
#[cfg(not(any(target_os = "linux", windows, test)))]
pub async fn read() -> Option<String> {
    None
}

#[cfg(not(any(target_os = "linux", windows, test)))]
pub async fn write(_: &str) {}

/// Os testes não tocam no que a pessoa copiou.
#[cfg(test)]
mod fake {
    use std::cell::RefCell;

    thread_local! {
        pub static COPIED: RefCell<String> = const { RefCell::new(String::new()) };
        pub static PASTED: RefCell<Vec<String>> = const { RefCell::new(vec![]) };
    }

    pub async fn read() -> Option<String> {
        Some(COPIED.with_borrow(String::clone)).filter(|text| !text.is_empty())
    }

    pub async fn write(text: &str) {
        PASTED.with_borrow_mut(|all| all.push(text.into()));
    }
}
