package com.bindnet.node.certificate

import android.app.Activity
import android.content.Intent
import android.widget.Toast
import com.bindnet.node.R
import com.bindnet.node.model.NodeViewModel

/** Um toque: o assistente faz o caminho e só para na confirmação e no código. */
internal fun Activity.installCertificate(model: NodeViewModel, open: (Intent) -> Unit) {
    val ca = model.node.current.value.pairing?.peerCa ?: return
    if (!model.installer.manual || !CertificateAssistant.supported(this)) return installByHand(model, open)
    CertificateAssistant.start(this, ca)?.let {
        open(it)
        Toast.makeText(this, "Ligue «${getString(R.string.assistant_name)}» e o resto é automático", Toast.LENGTH_LONG).show()
    }
}

internal fun Activity.installByHand(model: NodeViewModel, open: (Intent) -> Unit) {
    val screen = runCatching { model.installer.prepare(checkNotNull(model.node.current.value.pairing).peerCa) }
        .getOrElse { return model.say(it.message ?: "Não foi possível preparar o certificado.") }
    open(screen)
    // O caminho continua à vista já dentro das definições.
    if (model.installer.manual) Toast.makeText(this, CaInstaller.PATH, Toast.LENGTH_LONG).show()
}
