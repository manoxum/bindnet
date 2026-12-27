package com.bindnet.node.ui.control

import android.content.Intent
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import com.bindnet.node.control.ControlActivity
import com.bindnet.node.control.ControlCenter
import com.bindnet.node.control.ControlState
import com.bindnet.node.core.control.Session
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.ScreenTitle
import kotlinx.coroutines.delay

/** Uma sessão com o computador (controle remoto ou ecrã externo): pedir, esperar, abrir e encerrar. */
@Composable
fun AgreementScreen(center: ControlCenter, pairing: Pairing, session: Session, back: () -> Unit) {
    val state by center.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val open = { monitor: Boolean ->
        context.startActivity(Intent(context, ControlActivity::class.java).putExtra(ControlActivity.EXTRA_MONITOR, monitor))
    }
    BackHandler(onBack = back)
    FollowAgreement(center, state.pending)
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton(back) { Icon(Icons.Back, "Voltar") }
            if (session == Session.CONTROL) ScreenTitle("Controlar", "O rato e o teclado de ${pairing.peerName}, neste celular.")
            else ScreenTitle("Ecrã externo", "Este celular como extensão do ecrã de ${pairing.peerName}, sem o controlar.")
        }
        val agreement = state.of(session)
        val problem = state.problem(session)
        if (agreement == null) Panel {
            PanelHeader(
                sessionIcon(session), "Acordo de ${sessionName(session)}", problem.ifEmpty { "A perguntar ao computador…" },
                if (problem.isEmpty()) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error,
            )
        } else {
            if (session == Session.CONTROL) ControlPanels(center, agreement, state.busy, open)
            else DisplayPanels(center, agreement, state.busy, open)
            if (problem.isNotEmpty()) {
                Text(problem, Modifier.padding(horizontal = 4.dp), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.error)
            }
        }
    }
}

/** Atalho para uma sessão, no Início e no ecrã do computador. */
@Composable
fun ControlShortcut(center: ControlCenter, session: Session, open: () -> Unit) {
    val state by center.state.collectAsStateWithLifecycle()
    FollowAgreement(center, state.pending)
    val title = if (session == Session.CONTROL) "Controlar" else "Ecrã externo"
    Panel(onClick = open) {
        PanelHeader(sessionIcon(session), title, summary(state, session)) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
    }
}

private fun sessionIcon(session: Session) = if (session == Session.CONTROL) Icons.Mouse else Icons.Monitor

private fun sessionName(session: Session) = if (session == Session.CONTROL) "controle" else "ecrã externo"

private fun summary(state: ControlState, session: Session): String {
    val agreement = state.of(session)
    val active = if (session == Session.CONTROL) agreement?.controls() == true else agreement?.active() == true
    return when {
        agreement != null && active -> "Ativo · ${remaining(agreement)}"
        agreement?.pending == true -> "À espera de aceitação no computador."
        session == Session.CONTROL -> "Usar o rato e o teclado do computador daqui."
        else -> "Usar este celular como monitor do computador."
    }
}

/** O celular não recebe ligações: pergunta, mais vezes enquanto espera a resposta. */
@Composable
private fun FollowAgreement(center: ControlCenter, waiting: Boolean) {
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(center, waiting) {
        owner.repeatOnLifecycle(Lifecycle.State.STARTED) {
            while (true) {
                center.refresh()
                delay(if (waiting) 3_000 else 15_000)
            }
        }
    }
}
