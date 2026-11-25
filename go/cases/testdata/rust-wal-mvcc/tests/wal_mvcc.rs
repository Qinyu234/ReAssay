use std::ptr;

use wal_mvcc::{decode, encode, Engine, MvccError, Record, WalError};

#[test]
fn wal_round_trip_preserves_values_and_tombstones() {
    let records = [
        Record { sequence: 1, key: b"alpha", value: Some(b"one") },
        Record { sequence: 2, key: b"beta", value: Some(b"") },
        Record { sequence: 3, key: b"alpha", value: None },
    ];
    let bytes = encode(&records).unwrap();
    let decoded = decode(&bytes).unwrap();
    assert_eq!(decoded, records);
    assert_eq!(&bytes[..4], b"RMW1");
}

#[test]
fn decoded_records_borrow_the_input_buffer() {
    let bytes = encode(&[Record { sequence: 9, key: b"borrowed", value: Some(b"payload") }]).unwrap();
    let decoded = decode(&bytes).unwrap();
    let value_offset = bytes.windows(7).position(|window| window == b"payload").unwrap();
    let key_offset = bytes.windows(8).position(|window| window == b"borrowed").unwrap();
    assert!(ptr::eq(decoded[0].key, &bytes[key_offset..key_offset + 8]));
    assert!(ptr::eq(decoded[0].value.unwrap(), &bytes[value_offset..value_offset + 7]));
}

#[test]
fn malformed_wal_is_rejected() {
    assert_eq!(decode(b""), Err(WalError::Truncated));
    assert_eq!(decode(b"NOPE"), Err(WalError::InvalidMagic));
    let valid = encode(&[Record { sequence: 1, key: b"k", value: Some(b"v") }]).unwrap();
    for length in 0..valid.len() {
        assert!(decode(&valid[..length]).is_err());
    }
    let mut trailing = valid.clone();
    trailing.push(0);
    assert_eq!(decode(&trailing), Err(WalError::TrailingData));
    let mut empty_key = encode(&[Record { sequence: 1, key: b"k", value: None }]).unwrap();
    empty_key[16] = 0;
    assert_eq!(decode(&empty_key), Err(WalError::EmptyKey));
    assert_eq!(encode(&[Record { sequence: 1, key: b"", value: None }]), Err(WalError::EmptyKey));
}

#[test]
fn snapshots_are_stable_across_updates_and_deletes() {
    let mut engine = Engine::default();
    let empty = engine.snapshot();
    assert_eq!(empty.read(b"k"), None);

    engine.commit(&[Record { sequence: 1, key: b"k", value: Some(b"first") }]).unwrap();
    let first = engine.snapshot();
    engine.commit(&[Record { sequence: 2, key: b"k", value: Some(b"second") }]).unwrap();
    let second = engine.snapshot();
    engine.commit(&[Record { sequence: 3, key: b"k", value: None }]).unwrap();
    let deleted = engine.snapshot();

    assert_eq!(first.sequence(), 1);
    assert_eq!(first.read(b"k"), Some(b"first".as_slice()));
    assert_eq!(second.read(b"k"), Some(b"second".as_slice()));
    assert_eq!(deleted.read(b"k"), None);
    assert_eq!(empty.read(b"k"), None);
    assert_eq!(engine.latest_sequence(), 3);
}

#[test]
fn wal_replay_drives_snapshot_reads() {
    let source = [
        Record { sequence: 1, key: b"account", value: Some(b"100") },
        Record { sequence: 2, key: b"account", value: Some(b"125") },
        Record { sequence: 3, key: b"audit", value: Some(b"created") },
    ];
    let bytes = encode(&source).unwrap();
    let records = decode(&bytes).unwrap();
    let mut engine = Engine::default();
    engine.commit(&records).unwrap();
    let snapshot = engine.snapshot();
    assert_eq!(snapshot.read(b"account"), Some(b"125".as_slice()));
    assert_eq!(snapshot.read(b"audit"), Some(b"created".as_slice()));
    assert_eq!(engine.commit(&[]), Err(MvccError::EmptyCommit));
    assert_eq!(engine.apply(Record { sequence: 2, key: b"late", value: None }), Err(MvccError::OutOfOrder));
}
