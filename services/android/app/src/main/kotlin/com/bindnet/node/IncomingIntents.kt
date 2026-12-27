package com.bindnet.node

import android.app.Activity
import android.content.Intent
import android.net.Uri
import com.bindnet.node.control.ControlActivity
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.openInvite
import com.bindnet.node.model.sendFiles
import com.bindnet.node.model.sendText
import com.bindnet.node.model.showFiles

internal fun Activity.openLink(model: NodeViewModel, intent: Intent?) {
    // Reaberto pelos recentes traz o pedido antigo: não se repete.
    if (intent == null || intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return
    // «Usar como monitor extra» no computador abre o app por adb.
    if (intent.getBooleanExtra("monitor", false)) startActivity(Intent(this, ControlActivity::class.java))
    when (intent.action) {
        Intent.ACTION_VIEW -> intent.dataString?.let(model::openInvite)
        Intent.ACTION_SEND, Intent.ACTION_SEND_MULTIPLE -> receiveShared(model, intent)
        MainActivity.SHOW_FILES -> model.showFiles(true)
    }
}

/** Um link vem sem EXTRA_STREAM, às vezes com uma miniatura no ClipData que não é para enviar. */
private fun receiveShared(model: NodeViewModel, intent: Intent) {
    val text = intent.getStringExtra(Intent.EXTRA_TEXT).orEmpty()
    if (!intent.hasExtra(Intent.EXTRA_STREAM) && text.isNotBlank()) model.sendText(text) else model.sendFiles(sharedFiles(intent))
}

/** O Android põe no ClipData o que a outra app partilhou, com autorização de leitura. */
private fun sharedFiles(intent: Intent): List<Uri> =
    intent.clipData?.let { clip -> List(clip.itemCount) { clip.getItemAt(it).uri } }.orEmpty().filterNotNull()
