package com.bindnet.node.control

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.control.link.ControlListener
import com.bindnet.node.core.control.link.LinkInfo
import kotlinx.coroutines.flow.getAndUpdate
import kotlinx.coroutines.flow.update

internal class Arrivals(private val model: ControlViewModel) : ControlListener {
    /** Uma sessão já fechada ainda pode ter um aviso a caminho. */
    @Volatile var live = true

    override fun onLinks(links: List<LinkInfo>) {
        if (!live) return
        val before = model.mutable.getAndUpdate { it.copy(links = links) }.links
        // Sem canal o computador deixou de enviar: recomeça a imagem.
        if (before.isEmpty() && links.isNotEmpty()) model.viewer.resume()
    }

    override fun onGreeting(greeting: Greeting) {
        model.pointerSpeed.use(greeting.name)
        model.mutable.update { it.copy(computer = greeting) }
    }

    override fun onFrame(frame: Frame) {
        when (frame.kind) {
            Frame.CLIPBOARD -> model.clipboard.received(frame)
            Frame.SHOW_MONITOR -> model.showMonitor()
            else -> model.viewer.receive(frame)
        }
    }
}
