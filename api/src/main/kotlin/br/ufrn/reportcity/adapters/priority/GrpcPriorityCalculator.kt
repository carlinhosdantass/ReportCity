package br.ufrn.reportcity.adapters.priority

import br.ufrn.reportcity.domain.IssueData
import br.ufrn.reportcity.domain.PriorityAnalysis
import br.ufrn.reportcity.domain.PriorityCalculator
import br.ufrn.reportcity.priority.v1.PriorityServiceGrpcKt.PriorityServiceCoroutineStub
import br.ufrn.reportcity.priority.v1.calculatePriorityRequest
import io.grpc.ManagedChannel
import io.grpc.ManagedChannelBuilder
import io.grpc.StatusException
import io.grpc.StatusRuntimeException
import org.slf4j.LoggerFactory
import java.util.concurrent.TimeUnit
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds

class GrpcPriorityCalculator(
    private val channel: ManagedChannel,
    private val deadline: Duration = 800.milliseconds,
) : PriorityCalculator {
    private val stub = PriorityServiceCoroutineStub(channel)
    private val log = LoggerFactory.getLogger(GrpcPriorityCalculator::class.java)

    override suspend fun calculate(issue: IssueData): PriorityAnalysis = try {
        val response = stub
            .withDeadlineAfter(deadline.inWholeMilliseconds, TimeUnit.MILLISECONDS)
            .calculatePriority(calculatePriorityRequest {
                title = issue.title
                description = issue.description
                neighborhood = issue.neighborhood
                categoryId = issue.categoryId.toLong()
            })
        PriorityAnalysis(response.level, response.score, true)
    } catch (error: StatusException) {
        unavailable(error.status.code.name)
    } catch (error: StatusRuntimeException) {
        unavailable(error.status.code.name)
    }

    private fun unavailable(reason: String): PriorityAnalysis {
        log.warn("Priority service unavailable: {}", reason)
        return PriorityAnalysis("PENDING", 0, false)
    }

    fun close() {
        channel.shutdown().awaitTermination(1, TimeUnit.SECONDS)
    }

    companion object {
        fun connect(address: String) = GrpcPriorityCalculator(
            ManagedChannelBuilder.forTarget(address).usePlaintext().build(),
        )
    }
}
