package com.bindnet.node.core

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.peer.LanScanner
import java.net.Inet4Address
import java.net.InetAddress
import java.util.Base64
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class AddressTest {
    @Test fun normalizesWhatThePersonTypes() {
        assertEquals("192.168.1.10:8531", Channel.normalize(" 192.168.1.10 "))
        assertEquals("pc.lan:9000", Channel.normalize("PC.lan:9000"))
        assertEquals("https://mesh.exemplo.com", Channel.normalize("https://Mesh.exemplo.com:443/"))
        assertEquals("https://mesh.exemplo.com:8443", Channel.normalize("https://mesh.exemplo.com:8443"))
        for (bad in listOf("", "a b", "host:0", "host:x", "http://mesh.exemplo.com", "https://a.b/c", "https://u@a.b")) {
            assertNull(bad, Channel.normalize(bad))
        }
    }

    @Test fun buildsThePairingAddress() {
        assertEquals("http://10.0.0.2/_bindnet/pairing", Channel.pairingBase("10.0.0.2:8531"))
        assertEquals("https://a.b:8443/_bindnet/pairing", Channel.pairingBase("https://a.b:8443"))
        assertEquals(8443, Channel.servicePort("https://a.b:8443"))
        assertEquals(443, Channel.servicePort("https://a.b"))
    }

    @Test fun readsTheShortInvite() {
        val invite = Invite.parse("bindnet://pair?f=0123456789abcdef&n=Escrit%C3%B3rio%20%2B&g=m.a.com:8443&c=10.0.0.2,10.0.0.3:9000")!!
        assertEquals("Escritório +", invite.name)
        assertEquals("0123456789abcdef", invite.fingerprint)
        assertEquals(listOf("10.0.0.2:8531", "10.0.0.3:9000", "https://m.a.com:8443"), invite.addresses())
        assertEquals(listOf("10.0.0.2:8531"), Invite.parse("bindnet://pair?f=0123456789abcdef&n=&c=10.0.0.2")!!.addresses())
        assertNull(Invite.parse("bindnet://pair?n=PC&c=10.0.0.2"))
        assertNull(Invite.parse("bindnet://pair?f=0123456789abcdef&n=PC"))
    }

    @Test fun readsThePanelInvite() {
        val json = """{"v":1,"name":"Escritório","fingerprint":"0123456789abcdef","gateway":"https://m.a.com","channels":["10.0.0.2:8531"],"discoverPort":"8531"}"""
        val uri = "bindnet://pair?d=" + Base64.getUrlEncoder().withoutPadding().encodeToString(json.toByteArray())
        val invite = Invite.parse(uri)!!
        assertEquals("Escritório", invite.name)
        assertEquals(listOf("10.0.0.2:8531", "https://m.a.com"), invite.addresses())
        assertNull(Invite.parse("https://exemplo.com"))
        assertNull(Invite.parse("bindnet://pair?d=%%%"))
    }

    @Test fun servicesCoverSubdomainsOnly() {
        val pairing = Pairing("i", "", "", "f", "pc", emptyList(), services = listOf("app.a.bnet.com"))
        assertTrue(pairing.offers("app.a.bnet.com"))
        assertTrue(pairing.offers("x.app.a.bnet.com"))
        assertFalse(pairing.offers("outraapp.a.bnet.com"))
        assertFalse(pairing.offers("a.bnet.com"))
    }

    @Test fun scansAtMostTheOwn24() {
        val hosts = LanScanner.candidates(InetAddress.getByName("10.1.2.3") as Inet4Address, 16)
        assertEquals(253, hosts.size)
        assertEquals("10.1.2.1", hosts.first())
        assertFalse("10.1.2.3" in hosts)
    }
}
