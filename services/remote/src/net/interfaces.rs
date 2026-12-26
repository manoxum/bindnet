use std::net::IpAddr;

use if_addrs::{IfAddr, Interface};

use crate::link::Medium;

/// Redes de contentores, máquinas virtuais e túneis: nunca levam a outro nó por perto.
const VIRTUAL: [&str; 11] = ["bn-", "docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "tun", "tap", "wg", "mob"];

pub fn physical() -> Vec<Interface> {
    let all = if_addrs::get_if_addrs().unwrap_or_default();
    all.into_iter().filter(|i| !i.is_loopback() && !VIRTUAL.iter().any(|prefix| i.name.starts_with(prefix))).collect()
}

fn link_local(ip: &IpAddr) -> bool {
    matches!(ip, IpAddr::V6(v6) if v6.is_unicast_link_local())
}

/// Endereços a anunciar. O IPv6 local só interessa num cabo direto entre dois computadores.
pub fn addresses() -> Vec<String> {
    let direct = |i: &Interface| medium_of(&i.name).kind == "usb";
    physical().iter().filter(|i| i.ip().is_ipv4() || (link_local(&i.ip()) && direct(i))).map(|i| i.ip().to_string()).collect()
}

fn contains(interface: &Interface, target: &IpAddr) -> bool {
    match (&interface.addr, target) {
        (IfAddr::V4(own), IpAddr::V4(target)) => {
            let mask = u32::from(own.netmask);
            u32::from(own.ip) & mask == u32::from(*target) & mask && own.ip != *target
        }
        (IfAddr::V6(own), IpAddr::V6(target)) => own.ip.is_unicast_link_local() && target.is_unicast_link_local() && own.ip != *target,
        _ => false,
    }
}

/// Placas com ligação direta à rede do endereço; vazio se só se lá chega por um router.
pub fn towards(target: &IpAddr) -> Vec<Interface> {
    physical().into_iter().filter(|interface| contains(interface, target)).collect()
}

pub fn is_own(target: &IpAddr) -> bool {
    target.is_loopback() || if_addrs::get_if_addrs().unwrap_or_default().iter().any(|i| i.ip() == *target)
}

/// Meio físico da placa que tem este endereço.
pub fn medium_for(local: &IpAddr) -> Medium {
    if local.is_loopback() {
        // Só o `adb reverse` chega por aqui.
        return Medium { kind: "usb", name: "USB (adb)".into() };
    }
    let found = if_addrs::get_if_addrs().unwrap_or_default().into_iter().find(|i| i.ip() == *local);
    found.map_or(Medium { kind: "network", name: "Rede".into() }, |i| medium_of(&i.name))
}

#[cfg(target_os = "linux")]
pub fn medium_of(name: &str) -> Medium {
    let device = format!("/sys/class/net/{name}");
    let driver = std::fs::read_link(format!("{device}/device/driver")).unwrap_or_default();
    let driver = driver.file_name().unwrap_or_default().to_string_lossy();
    if std::path::Path::new(&format!("{device}/wireless")).exists() {
        Medium { kind: "network", name: format!("Wi-Fi ({name})") }
    } else if name.starts_with("thunderbolt") || ["rndis_host", "cdc_ncm", "cdc_ether", "ipheth", "thunderbolt-net"].contains(&&*driver) {
        Medium { kind: "usb", name: format!("USB ({name})") }
    } else {
        Medium { kind: "network", name: format!("Cabo ({name})") }
    }
}

#[cfg(not(target_os = "linux"))]
pub fn medium_of(name: &str) -> Medium {
    let lower = name.to_lowercase();
    let usb = ["usb", "thunderbolt", "rndis", "ncm"].iter().any(|word| lower.contains(word));
    Medium { kind: if usb { "usb" } else { "network" }, name: name.into() }
}
