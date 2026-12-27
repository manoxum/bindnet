package com.bindnet.node.core.certificates

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** Textos recolhidos num TCL T774H (Android 11, português). */
class CertificateWalkTest {
    private val labels = SettingsLabels("Encriptação e credenciais", "Instalar do armazenamento", "Certificado de CA", "Instalar assim mesmo")
    private val walk = CertificateWalk(labels, PickerLabels("Mostrar raízes", "Transferências"), "bindnet-ca.crt")

    private fun row(text: String) = ScreenText(text, true)
    private fun title(text: String) = ScreenText(text, false)

    @Test
    fun percorreAsDefinicoesEParaNaConfirmacao() {
        assertEquals(WalkStep.Scroll, walk.inSettings(listOf(title("Segurança e biométrica"), row("Espaço privado")), 1_000))
        assertEquals(WalkStep.Tap(1), walk.inSettings(listOf(title("Segurança e biométrica"), row(labels.credentials)), 2_000))
        assertEquals(WalkStep.Tap(1), walk.inSettings(listOf(title(labels.credentials), row(labels.install)), 3_000))
        assertEquals(WalkStep.Tap(1), walk.inSettings(listOf(title(labels.install), row(labels.authority), row("Certificado do utilizador")), 4_000))
        assertEquals(WalkStep.Wait, walk.inSettings(listOf(title("Aviso"), row(labels.confirm), row("Não instalar")), 5_000))
        // Código do celular, e a lista que volta a aparecer por instantes.
        assertEquals(WalkStep.Wait, walk.inSettings(listOf(title("Confirme o seu PIN")), 6_000))
        assertEquals(WalkStep.Wait, walk.inSettings(listOf(row(labels.authority)), 9_000))
        assertFalse(walk.picked)
        assertEquals(WalkStep.Tap(1), walk.inPicker(listOf(title("bindnet-local-ca.crt"), title("bindnet-ca.crt")), 10_000))
        assertTrue(walk.picked)
    }

    @Test
    fun vaiAsTransferenciasBuscarOFicheiro() {
        val recent = listOf(row("Imagens"), row("Mostrar raízes"), title("Recentes"), title("TRT261223120054119.pdf"))
        val menu = recent + listOf(title("Abrir de"), row("Recentes"), row("Documentos"), row("Transferências"))
        val top = listOf(title("Transferências"), row("Imagens"), row("Mostrar raízes"), title("hayase"))
        walk.inSettings(listOf(row(labels.confirm)), 1_000)
        assertEquals(WalkStep.Tap(1), walk.inPicker(recent, 5_000))
        assertEquals(WalkStep.Wait, walk.inPicker(recent, 5_350))
        assertEquals(WalkStep.Tap(7), walk.inPicker(menu, 5_700))
        // A pasta abre; se o ficheiro não estiver à vista, desce em vez de voltar ao menu.
        assertEquals(WalkStep.Wait, walk.inPicker(top, 6_050))
        assertEquals(WalkStep.Scroll, walk.inPicker(top, 6_700))
        assertFalse(walk.picked)
        assertEquals(WalkStep.Tap(4), walk.inPicker(top + title("bindnet-ca.crt"), 7_700))
        assertTrue(walk.picked)
    }

    @Test
    fun naoEscolheFicheirosSemAConfirmacao() {
        assertEquals(WalkStep.Wait, walk.inPicker(listOf(title("bindnet-ca.crt")), 1_000))
        assertEquals(WalkStep.Wait, walk.inPicker(listOf(row("Mostrar raízes")), 5_000))
    }

    @Test
    fun naoRepeteOToqueEnquantoOEcraMuda() {
        val screen = listOf(row(labels.credentials))
        assertEquals(WalkStep.Tap(0), walk.inSettings(screen, 1_000))
        assertEquals(WalkStep.Wait, walk.inSettings(screen, 1_400))
        assertEquals(WalkStep.Tap(0), walk.inSettings(screen, 4_000))
    }
}
