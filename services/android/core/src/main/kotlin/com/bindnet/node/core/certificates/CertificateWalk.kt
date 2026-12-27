package com.bindnet.node.core.certificates

/** Um texto visível; tappable = a linha onde está aceita um toque. */
data class ScreenText(val text: String, val tappable: Boolean)

/** Textos das definições deste celular, no idioma dele. */
data class SettingsLabels(val credentials: String, val install: String, val authority: String, val confirm: String)

/** Textos do seletor de ficheiros: o botão do menu lateral e a pasta onde fica a AC. */
data class PickerLabels(val menu: String, val downloads: String)

sealed interface WalkStep {
    /** Tocar no texto com este índice. */
    data class Tap(val index: Int) : WalkStep
    data object Scroll : WalkStep

    /** Nada a fazer: o ecrã está a mudar ou é a vez da pessoa. */
    data object Wait : WalkStep
}

/**
 * Caminho das definições até instalar a AC. Decide só o próximo toque; a
 * confirmação do aviso e o código do celular são sempre da pessoa: a partir do
 * aviso não se toca em mais nada das definições.
 */
class CertificateWalk(
    private val labels: SettingsLabels,
    private val picker: PickerLabels,
    private val fileName: String,
) {
    private var confirming = false
    private var lastTap: Pair<String, Long>? = null
    private var lastScroll = 0L

    /** O ficheiro já foi escolhido: falta o Android acabar. */
    var picked = false
        private set

    fun inSettings(texts: List<ScreenText>, now: Long): WalkStep {
        if (texts.any { it.text == labels.confirm }) confirming = true
        if (confirming) return WalkStep.Wait
        // Do ecrã mais fundo para o primeiro: o título de um ecrã repete a linha que o abriu.
        for (label in listOf(labels.authority, labels.install, labels.credentials)) {
            val index = texts.indexOfFirst { it.text == label && it.tappable }
            if (index >= 0) return tap(label, index, now)
        }
        return scroll(now)
    }

    /**
     * No seletor de ficheiros só depois de a pessoa confirmar, e só o ficheiro da
     * AC. O seletor abre em «Recentes», que não o mostra: vai-se pelo menu lateral
     * às transferências.
     */
    fun inPicker(texts: List<ScreenText>, now: Long): WalkStep {
        if (!confirming) return WalkStep.Wait
        val file = texts.indexOfFirst { it.text == fileName }
        if (file >= 0) return tap(fileName, file, now).also { if (it is WalkStep.Tap) picked = true }
        // Tocável é a linha do menu; sem toque é o título da pasta já aberta.
        val folder = texts.indexOfFirst { it.text == picker.downloads && it.tappable }
        if (folder >= 0) return tap(picker.downloads, folder, now)
        val menu = texts.indexOfFirst { it.text == picker.menu && it.tappable }
        if (menu >= 0 && texts.none { it.text == picker.downloads }) return tap(picker.menu, menu, now)
        return scroll(now)
    }

    /** Desce a lista, depois de o último toque ou deslize ter assentado. */
    private fun scroll(now: Long): WalkStep {
        if (now - lastScroll < SETTLE_MS || lastTap?.let { now - it.second < SETTLE_MS } == true) return WalkStep.Wait
        lastScroll = now
        return WalkStep.Scroll
    }

    /** O mesmo toque só se repete se o ecrã não mudou entretanto. */
    private fun tap(label: String, index: Int, now: Long): WalkStep {
        lastTap?.let { (last, time) -> if (last == label && now - time < RETRY_MS) return WalkStep.Wait }
        lastTap = label to now
        return WalkStep.Tap(index)
    }

    private companion object {
        const val RETRY_MS = 2_500L
        const val SETTLE_MS = 900L
    }
}
