package br.ufrn.reportcity.adapters.priority

import br.ufrn.reportcity.domain.IssueData
import br.ufrn.reportcity.priority.v1.CalculatePriorityRequest
import br.ufrn.reportcity.priority.v1.CalculatePriorityResponse
import br.ufrn.reportcity.priority.v1.PriorityServiceGrpcKt.PriorityServiceCoroutineImplBase
import br.ufrn.reportcity.priority.v1.calculatePriorityResponse
import io.grpc.Server
import io.grpc.inprocess.InProcessChannelBuilder
import io.grpc.inprocess.InProcessServerBuilder
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlin.test.AfterTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.measureTime

class GrpcPriorityCalculatorTest {
    private val servers = mutableListOf<Server>()
    private val channels = mutableListOf<GrpcPriorityCalculator>()
    private val issue = IssueData("Hole", "Risk of accident", "Center", 1)

    private fun client(name: String, service: PriorityServiceCoroutineImplBase): GrpcPriorityCalculator {
        servers += InProcessServerBuilder.forName(name).directExecutor().addService(service).build().start()
        return GrpcPriorityCalculator(
            InProcessChannelBuilder.forName(name).directExecutor().build(),
            200.milliseconds,
        ).also { channels += it }
    }

    @AfterTest
    fun close() {
        channels.forEach { it.close() }
        servers.forEach { it.shutdownNow() }
    }

    @Test
    fun `calls the grpc service and returns its priority`() = runBlocking {
        val calculator = client("fast", object : PriorityServiceCoroutineImplBase() {
            override suspend fun calculatePriority(request: CalculatePriorityRequest): CalculatePriorityResponse =
                calculatePriorityResponse { level = "CRITICAL"; score = 90 }
        })
        val result = calculator.calculate(issue)
        assertTrue(result.available)
        assertEquals("CRITICAL", result.level)
        assertEquals(90, result.score)
    }

    @Test
    fun `deadline failure returns fallback without blocking the api`() = runBlocking {
        val calculator = client("slow", object : PriorityServiceCoroutineImplBase() {
            override suspend fun calculatePriority(request: CalculatePriorityRequest): CalculatePriorityResponse {
                delay(5_000)
                return calculatePriorityResponse { level = "LOW" }
            }
        })
        lateinit var result: br.ufrn.reportcity.domain.PriorityAnalysis
        val elapsed = measureTime { result = calculator.calculate(issue) }
        assertFalse(result.available)
        assertEquals("PENDING", result.level)
        assertTrue(elapsed < 1_000.milliseconds)
    }

    @Test
    fun `unavailable service returns fallback`() = runBlocking {
        val calculator = GrpcPriorityCalculator(
            InProcessChannelBuilder.forName("missing").directExecutor().build(),
            100.milliseconds,
        ).also { channels += it }
        assertEquals("PENDING", calculator.calculate(issue).level)
    }
}
