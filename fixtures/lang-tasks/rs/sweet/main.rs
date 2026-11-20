// 边缘网关：定长二进制帧的零分配解析 + 环形缓冲背压。
// Rust 的主场在这里——没有运行时、内存布局能钉死、越界与悬垂在编译期就过不去。
// 帧永远 8 字节、环形永远 CAP 个槽位：峰值内存是常数，与流量无关。
const FRAME: usize = 8;
const MAGIC: u8 = 0xA5;
const CAP: usize = 4;

#[derive(Clone, Copy)]
struct Frame {
    seq: u16,
    payload: [u8; 4],
}

fn crc8(bytes: &[u8]) -> u8 {
    let mut crc = 0u8;
    for byte in bytes {
        crc ^= byte;
        for _ in 0..8 {
            crc = if crc & 0x80 != 0 {
                (crc << 1) ^ 0x07
            } else {
                crc << 1
            };
        }
    }
    crc
}

fn encode(seq: u16, payload: [u8; 4]) -> [u8; FRAME] {
    let mut out = [0u8; FRAME];
    out[0] = MAGIC;
    out[1..3].copy_from_slice(&seq.to_le_bytes());
    out[3..7].copy_from_slice(&payload);
    out[7] = crc8(&out[..7]);
    out
}

struct Ring {
    slots: [Option<Frame>; CAP],
    head: usize,
    len: usize,
    overwritten: usize,
}

impl Ring {
    fn new() -> Self {
        Self {
            slots: [None; CAP],
            head: 0,
            len: 0,
            overwritten: 0,
        }
    }

    fn push(&mut self, frame: Frame) {
        if self.len == CAP {
            self.head = (self.head + 1) % CAP;
            self.len -= 1;
            self.overwritten += 1;
        }
        let slot = (self.head + self.len) % CAP;
        self.slots[slot] = Some(frame);
        self.len += 1;
    }

    fn drain(&mut self) -> Vec<Frame> {
        let mut out = Vec::with_capacity(self.len);
        while self.len > 0 {
            out.push(self.slots[self.head].take().expect("slot"));
            self.head = (self.head + 1) % CAP;
            self.len -= 1;
        }
        out
    }
}

fn main() {
    let mut stream = Vec::with_capacity(FRAME * 8);
    for seq in 1..=8u16 {
        stream.extend_from_slice(&encode(seq, [seq as u8, 0, 0, 0]));
    }
    // 第 3 帧校验坏、第 4 帧魔数坏：线上就是这样坏的。
    stream[2 * FRAME + 7] ^= 0xFF;
    stream[3 * FRAME] = 0x00;

    let (mut ok, mut magic_bad, mut crc_bad) = (0, 0, 0);
    let mut ring = Ring::new();
    for chunk in stream.chunks_exact(FRAME) {
        if chunk[0] != MAGIC {
            magic_bad += 1;
            continue;
        }
        if crc8(&chunk[..7]) != chunk[7] {
            crc_bad += 1;
            continue;
        }
        let seq = u16::from_le_bytes([chunk[1], chunk[2]]);
        let mut payload = [0u8; 4];
        payload.copy_from_slice(&chunk[3..7]);
        ok += 1;
        ring.push(Frame { seq, payload });
    }

    println!(
        "frames={} ok={} magic_bad={} crc_bad={}",
        stream.len() / FRAME,
        ok,
        magic_bad,
        crc_bad
    );
    println!("ring cap={} pushed={} overwritten={}", CAP, ok, ring.overwritten);

    let drained = ring.drain();
    let seqs: Vec<String> = drained.iter().map(|frame| frame.seq.to_string()).collect();
    println!(
        "drained seq={} payload={:02x?}",
        seqs.join(","),
        drained[0].payload
    );
}
