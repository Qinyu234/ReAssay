use std::sync::mpsc;
use std::thread;

fn main() {
    let words: Vec<&str> = vec!["rust", "safe", "fast", "fearless", "parallel", "systems"];
    let (sender, receiver) = mpsc::channel();
    for chunk in words.chunks(2) {
        let sender = sender.clone();
        let owned: Vec<String> = chunk.iter().map(|word| (*word).to_string()).collect();
        thread::spawn(move || {
            let count = owned.len();
            let bytes: usize = owned.iter().map(|word| word.len()).sum();
            sender.send((count, bytes)).expect("send");
        });
    }
    drop(sender);
    let mut chunks = 0usize;
    let mut received_words = 0usize;
    let mut bytes = 0usize;
    for (count, size) in receiver {
        chunks += 1;
        received_words += count;
        bytes += size;
    }
    println!("RUST_OK words={} chunks={} bytes={}", received_words, chunks, bytes);
}
