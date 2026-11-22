// 借用练习题：函数承诺返回可变引用，实现却用了只读的 first()。
// 编译器会报 E0308；把只读借用换成 first_mut() 就能通过。
pub fn first_mut(xs: &mut Vec<i32>) -> &mut i32 {
    match xs.first() {
        Some(first) => first,
        None => panic!("empty"),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn can_mutate_the_first_element() {
        let mut xs = vec![1, 2, 3];
        *first_mut(&mut xs) = 10;
        assert_eq!(xs, vec![10, 2, 3]);
    }

    #[test]
    fn returns_the_only_element() {
        let mut xs = vec![9];
        *first_mut(&mut xs) += 1;
        assert_eq!(xs, vec![10]);
    }
}
