#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Customer {
    Member,
    Guest,
}

pub fn discount_cents(amount_cents: u32, customer: Customer) -> u32 {
    if let Customer::Member = customer {
        amount_cents / 10
    } else {
        0
    }
}

pub fn payable_cents(amount_cents: u32, customer: Customer) -> u32 {
    amount_cents - discount_cents(amount_cents, customer)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn members_get_a_tenth_off() {
        assert_eq!(discount_cents(1_000, Customer::Member), 100);
        assert_eq!(payable_cents(1_000, Customer::Member), 900);
    }

    #[test]
    fn guests_pay_full_price() {
        assert_eq!(discount_cents(1_000, Customer::Guest), 0);
        assert_eq!(payable_cents(1_000, Customer::Guest), 1_000);
    }
}
