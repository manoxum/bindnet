//! Velocidade do ponteiro em cada nó.

/// Num celular o movimento por defeito vai a dobrar: a um por um atravessa-se devagar.
pub fn factor(percent: u32, phone: bool) -> f32 {
    let percent = match percent {
        0 if phone => 200,
        0 => 100,
        chosen => chosen.clamp(25, 400),
    };
    percent as f32 / 100.0
}

#[cfg(test)]
mod tests {
    #[test]
    fn phone_moves_double_by_default_and_the_choice_wins() {
        assert_eq!((super::factor(0, true), super::factor(0, false)), (2.0, 1.0));
        assert_eq!((super::factor(150, true), super::factor(9000, false)), (1.5, 4.0));
    }
}
