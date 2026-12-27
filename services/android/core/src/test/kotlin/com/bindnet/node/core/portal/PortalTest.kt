package com.bindnet.node.core.portal

import com.bindnet.node.core.pairing.ProtocolJson
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class PortalTest {
    @Test
    fun reconheceVouchersEscritosDeQualquerForma() {
        val expected = PortalCode.Voucher("AB12-CD34-EF56")
        listOf("AB12-CD34-EF56", " ab12cd34ef56\n", "ab12 cd34 ef56").forEach { assertEquals(expected, PortalCode.parse(it)) }
        listOf("", "AB12", "AB12-CD34-EF567", "bindnet://pair?d=x").forEach { assertNull(PortalCode.parse(it)) }
    }

    @Test
    fun soAbreLigacoesDeCaixasDeRececao() {
        val box = "http://bindnet.local.com/enviar/3f2a-9b"
        assertEquals(PortalCode.DropBox(box), PortalCode.parse(box))
        listOf("https://exemplo.com/", "javascript:alert(1)", "https://x.com/enviar/a?b=c").forEach { assertNull(PortalCode.parse(it)) }
    }

    @Test
    fun leARespostaDoComputador() {
        assertFalse(ProtocolJson.decodeFromString<PortalView>("""{"connected":false}""").connected)
        val view = ProtocolJson.decodeFromString<PortalView>(
            """{"connected":true,"me":{"mac":"a","blocked":false,"limitType":"quota","blockedByCredit":false,"balanceBytes":0,"plafondBytes":null,
            "quotaPeriods":[{"periodType":"daily","quotaBytes":100,"quotaUnit":"mbyte","downloadBytes":30,"uploadBytes":10,"periodStart":"","periodEnd":"","blocked":false}]},
            "messages":[{"id":"1","body":"Olá","urgent":true,"createdAt":"2026-12-25T00:00:00Z"}],"history":[{"entryType":"voucher_redemption","amountBytes":5,"createdAt":"2026-12-25T00:00:00Z"}]}""",
        )
        assertEquals(40L, view.me!!.quotaPeriods.single().usedBytes)
        assertEquals("Olá", view.messages.single().body)
        assertEquals(5L, view.history.single().amountBytes)
    }
}
