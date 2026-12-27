package com.bindnet.node.core.control

import com.bindnet.node.core.control.input.Keys
import com.bindnet.node.core.control.link.LinkSet
import com.bindnet.node.core.control.link.Path
import com.bindnet.node.core.control.link.SendQueue
import com.bindnet.node.core.control.link.hex
import com.bindnet.node.core.pairing.ProtocolJson
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ControlChoiceTest {
    private class FakePath(override var millis: Double?) : Path {
        override var alive = true
        val sent = mutableListOf<Frame>()
        override fun send(frame: Frame) { sent += frame }
    }

    @Test fun joinsMotionWaitingBehindABusySocket() {
        val queue = SendQueue()
        repeat(100) { queue.push(Frame.motion(1f, -0.5f)) }
        queue.push(Frame.button(Keys.LEFT_BUTTON, true))
        queue.push(Frame.motion(2f, 2f))
        queue.push(Frame.pointer(0.1f, 0.1f))
        queue.push(Frame.pointer(1f, 0f))
        queue.finish()
        queue.push(Frame.motion(9f, 9f))
        val out = generateSequence(queue::take).toList()
        assertEquals(listOf(Frame.MOTION, Frame.BUTTON, Frame.MOTION, Frame.POINTER), out.map { it.kind })
        assertEquals(Frame.motion(100f, -50f).data.hex(), out[0].data.hex())
        assertEquals("ffff0000", out[3].data.hex())
    }

    @Test fun switchesOnlyWithClearGainAndNothingHeld() {
        val links = LinkSet<FakePath>()
        val slow = FakePath(20.0)
        val fast = FakePath(15.0)
        links.add(slow)
        links.add(fast)
        assertTrue(links.choose() === slow)
        links.send(Frame.key(Keys.CTRL, true))
        fast.millis = 2.0
        assertTrue("com uma tecla premida não muda", links.choose() === slow)
        links.send(Frame.key(Keys.CTRL, false))
        assertTrue(links.choose() === fast)
        assertEquals(Frame.HELD, fast.sent.single().kind)
        assertEquals(0, fast.sent.single().data.size)
    }

    @Test fun aDeadLinkHandsOverWhatIsHeld() {
        val links = LinkSet<FakePath>()
        val first = FakePath(1.0)
        val second = FakePath(90.0)
        links.add(first)
        links.add(second)
        links.send(Frame.button(Keys.LEFT_BUTTON, true))
        first.alive = false
        assertTrue(links.send(Frame.motion(1f, 1f)))
        assertEquals("0110", second.sent.first().data.hex())
        second.alive = false
        assertFalse(links.send(Frame.motion(1f, 1f)))
        assertNull(links.choose())
    }

    @Test fun encodesLikeTheTable() {
        assertEquals("3fc00000c0000000", Frame.motion(1.5f, -2f).data.hex())
        assertEquals("00000078ffffff88", Frame.scroll(120, -120).data.hex())
        assertEquals("011001", Frame.button(Keys.LEFT_BUTTON, true).data.hex())
        assertEquals("001d00", Frame.key(Keys.CTRL, false).data.hex())
        val video = MediaPacket.video(byteArrayOf(1, 0, 0, 0, 0, 0, 0, 1, 0, 42))!!
        assertTrue(video.key && video.micros == 256L && video.size == 1)
        assertNull(MediaPacket.audio(ByteArray(8)))
    }

    @Test fun readsTheAgreementFromTheComputer() {
        val agreement = ProtocolJson.decodeFromString<ControlAgreement>(
            """{"state":"active","grantId":"ab","mode":"send","minutes":15,"screen":true,"expiresAt":1000}""",
        )
        assertTrue(agreement.controls(now = 999))
        assertFalse(agreement.controls(now = 1000))
        assertFalse(agreement.copy(mode = ControlAgreement.RECEIVE).controls(now = 1))
        assertTrue(agreement.copy(expiresAt = 0).controls())
    }

    @Test fun theDisplayGrantOnlyConnectsWithoutControl() {
        val control = ControlAgreement(state = ControlAgreement.ACTIVE, grantId = "c", mode = ControlAgreement.SEND)
        val display = ControlAgreement(state = ControlAgreement.ACTIVE, grantId = "d", mode = ControlAgreement.RECEIVE)
        assertTrue(connectionGrant(control, display) == control)
        assertTrue(connectionGrant(ControlAgreement(), display) == display)
        assertNull(connectionGrant(null, display.copy(expiresAt = 10), now = 11))
    }
}
