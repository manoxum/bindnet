package com.bindnet.node.core.pairing

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test

/** Vetores iguais aos de services/backend/internal/pairing/mobile_vectors_test.go. */
class PairingCryptoTest {
    private val private = "77076d0a7318a57d3c16c17251b266452dfa2f2a9c0ae7e4b9e0d7d2e4a7a4a1"
    private val peer = "de9edb7d7b7dc1b4d35b61c2ece435373f8343c85b78674dadfc7e146f882b4f"
    private val shared = "b5d0a7b306726cc4558e6960bf7fdc59ef7a5724d154e090bf9fb2c894277f51"
    private val id = "11111111-2222-4333-8444-555555555555"
    private val path = "/api/mesh/pairing/$id/status"

    @Test fun matchesTheGoBackend() {
        assertEquals(shared, PairingCrypto.deriveSharedKey(private, peer))
        assertEquals(
            "6d5528f1b4d8d1b73a579a37796f9ef9ca24db1701fcc53bf9a52eebb8b9d1f1",
            PairingCrypto.sign(shared, "GET", path, 1766650000, ByteArray(0)),
        )
        assertEquals("$id.f9f161cb233787e0dc60a252ceca776ee2dc005258eb0574", PairingCrypto.token(id, shared))
        assertEquals("975 972", PairingCrypto.verificationCode(peer, "ab" + peer.drop(2)))
    }

    @Test fun bothSidesDeriveTheSameKey() {
        val a = PairingCrypto.newKeyPair()
        val b = PairingCrypto.newKeyPair()
        assertEquals(PairingCrypto.deriveSharedKey(a.privateHex, b.publicHex), PairingCrypto.deriveSharedKey(b.privateHex, a.publicHex))
    }

    @Test fun refusesTamperedOrOldResponses() {
        val body = "{}".toByteArray()
        val signature = PairingCrypto.sign(shared, "RESPONSE", path, 1000, body)
        assertNull(PairingCrypto.verify(shared, "RESPONSE", path, "1000", signature, body, 1100))
        assertNotNull(PairingCrypto.verify(shared, "RESPONSE", path, "1000", signature, "{ }".toByteArray(), 1100))
        assertNotNull(PairingCrypto.verify(shared, "RESPONSE", path, "1000", signature, body, 1400))
        assertNotNull(PairingCrypto.verify(shared, "RESPONSE", path, null, null, body, 1000))
    }
}
