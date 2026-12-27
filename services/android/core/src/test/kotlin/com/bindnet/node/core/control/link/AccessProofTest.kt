package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.accessProof
import org.junit.Assert.assertEquals
import org.junit.Test

class AccessProofTest {
    /** O vetor de password_test.go no backend. */
    @Test fun sameProofAsTheComputer() = assertEquals(
        "577d74b4d379ab20514cf7792fb9db37bc48871dd9b05e51bcece919aec4f9e7",
        accessProof("senha-do-ensaio", "11111111-2222-4333-8444-555555555555", "000102030405060708090a0b0c0d0e0f"),
    )
}
