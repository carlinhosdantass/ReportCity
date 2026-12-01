package br.ufrn.reportcity.architecture.violation.domain

import io.ktor.http.HttpStatusCode

class FrameworkContamination {
    fun status(): HttpStatusCode = HttpStatusCode.OK
}
