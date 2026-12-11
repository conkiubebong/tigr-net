use std::net::{IpAddr, SocketAddr};
use std::io::BufRead;
fn main() {
    let stdin = std::io::stdin();
    for line in stdin.lock().lines() {
        let l = line.unwrap();
        let f: Vec<&str> = l.split('\t').collect();
        let kind = f[0];
        let inp = f[1].replace("<SP>", " ");
        if kind == "ip" {
            match inp.parse::<IpAddr>() { Ok(a) => println!("ip\t{}\t1\t{}", f[1], a), Err(_) => println!("ip\t{}\t0\t", f[1]) }
        } else if kind == "ap" {
            match inp.parse::<SocketAddr>() { Ok(a) => println!("ap\t{}\t1\t{}", f[1], a), Err(_) => println!("ap\t{}\t0\t", f[1]) }
        }
    }
}