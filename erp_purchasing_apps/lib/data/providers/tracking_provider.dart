import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:erp_purchasing_apps/data/repositories/tracking_repository.dart';
import 'package:erp_purchasing_apps/data/models/tracking_model.dart';
import 'package:erp_purchasing_apps/core/service/api_service.dart';
import 'package:erp_purchasing_apps/core/constants/api_constants.dart';

// ============================================
// REPOSITORY PROVIDER
// ============================================

final trackingRepositoryProvider = Provider<TrackingRepository>((ref) {
  return TrackingRepository();
});

// ============================================
// DASHBOARD STATS MODEL
// ============================================

class DashboardStats {
  final int totalPR;
  final int totalPO;
  final int totalLPB;
  final int totalPayments;
  final int pendingPR;
  final int pendingPO;
  final int pendingPayments;
  final int overduePayments;
  final int lowStockItems;
  final int incomingShipments;
  final double totalSpending;
  final DateTime generatedAt;

  DashboardStats({
    required this.totalPR,
    required this.totalPO,
    required this.totalLPB,
    required this.totalPayments,
    required this.pendingPR,
    required this.pendingPO,
    required this.pendingPayments,
    required this.overduePayments,
    required this.lowStockItems,
    required this.incomingShipments,
    required this.totalSpending,
    required this.generatedAt,
  });

  factory DashboardStats.fromJson(Map<String, dynamic> json) {
    return DashboardStats(
      totalPR: json['total_pr'] ?? 0,
      totalPO: json['total_po'] ?? 0,
      totalLPB: json['total_lpb'] ?? 0,
      totalPayments: json['total_payments'] ?? 0,
      pendingPR: json['pending_pr'] ?? 0,
      pendingPO: json['pending_po'] ?? 0,
      pendingPayments: json['pending_payments'] ?? 0,
      overduePayments: json['overdue_payments'] ?? 0,
      lowStockItems: json['low_stock_items'] ?? 0,
      incomingShipments: json['incoming_shipments'] ?? 0,
      totalSpending: (json['total_spending'] ?? 0).toDouble(),
      generatedAt: json['generated_at'] != null
          ? DateTime.parse(json['generated_at'])
          : DateTime.now(),
    );
  }
}

// ============================================
// DASHBOARD STATS PROVIDER
// ============================================

// Perbaikan di tracking_provider.dart

final dashboardStatsProvider =
    FutureProvider.autoDispose<DashboardStats>((ref) async {
  final apiService = ApiService();

  try {
    print(' Fetching dashboard stats...');
    final response = await apiService.get(ApiEndpoints.dashboardStats);

    print(' Dashboard Stats Response:');
    print('  - Success: ${response.success}');
    print('  - Data: ${response.data}');

    if (response.success && response.data != null) {
      final stats = DashboardStats.fromJson(response.data);
      print(' Dashboard stats loaded successfully');
      return stats;
    }

    // Return empty stats instead of throwing
    print(' Dashboard stats data is null, returning empty stats');
    return DashboardStats(
      totalPR: 0,
      totalPO: 0,
      totalLPB: 0,
      totalPayments: 0,
      pendingPR: 0,
      pendingPO: 0,
      pendingPayments: 0,
      overduePayments: 0,
      lowStockItems: 0,
      incomingShipments: 0,
      totalSpending: 0,
      generatedAt: DateTime.now(),
    );
  } catch (e, stackTrace) {
    print('Dashboard stats error: $e');
    print('Stack trace: $stackTrace');

    return DashboardStats(
      totalPR: 0,
      totalPO: 0,
      totalLPB: 0,
      totalPayments: 0,
      pendingPR: 0,
      pendingPO: 0,
      pendingPayments: 0,
      overduePayments: 0,
      lowStockItems: 0,
      incomingShipments: 0,
      totalSpending: 0,
      generatedAt: DateTime.now(),
    );
  }
});

final recentActivitiesProvider =
    FutureProvider.autoDispose<List<ActivityLog>>((ref) async {
  final repository = ref.read(trackingRepositoryProvider);

  try {
    print(' Fetching recent activities...');
    final logs = await repository.getAllActivityLogs();

    if (logs == null) {
      print(' Activity logs is null, returning empty list');
      return [];
    }

    print(' Found ${logs.length} activity logs');
    return logs.take(10).toList();
  } catch (e, stackTrace) {
    print(' Recent activities error: $e');
    print('Stack trace: $stackTrace');
    return []; 
  }
});

final class TrackingRepositoryFixed {
  final ApiService _apiService = ApiService();

  Future<List<ActivityLog>> getAllActivityLogs({
    String? userId,
    String? action,
    String? entityType,
    String? entityId,
    DateTime? fromDate,
    DateTime? toDate,
    String? search,
  }) async {
    try {
      final queryParams = <String, dynamic>{};

      if (userId != null) queryParams['user_id'] = userId;
      if (action != null) queryParams['action'] = action;
      if (entityType != null) queryParams['entity_type'] = entityType;
      if (entityId != null) queryParams['entity_id'] = entityId;
      if (fromDate != null) {
        queryParams['from_date'] = fromDate.toIso8601String().split('T')[0];
      }
      if (toDate != null) {
        queryParams['to_date'] = toDate.toIso8601String().split('T')[0];
      }
      if (search != null) queryParams['search'] = search;

      print(' Fetching activity logs with params: $queryParams');

      final response = await _apiService.get(
        ApiEndpoints.activityLogs,
        queryParameters: queryParams,
      );

      print(' Activity Logs Response:');
      print('  - Success: ${response.success}');
      print('  - Data type: ${response.data?.runtimeType}');
      print('  - Data: ${response.data}');

      if (response.success) {
        if (response.data == null) {
          print(' Activity logs data is null from backend');
          return [];
        }

        if (response.data is! List) {
          print(
              ' Activity logs data is not a List: ${response.data.runtimeType}');
          return [];
        }

        final List<dynamic> dataList = response.data as List<dynamic>;

        if (dataList.isEmpty) {
          print(' Activity logs list is empty');
          return [];
        }

        print(' Parsing ${dataList.length} activity logs');

        final logs = <ActivityLog>[];
        for (var i = 0; i < dataList.length; i++) {
          try {
            final log = ActivityLog.fromJson(dataList[i]);
            logs.add(log);
          } catch (e) {
            print(' Failed to parse activity log at index $i: $e');
            // Continue with next item instead of failing completely
          }
        }

        return logs;
      }

      print(' Activity logs request was not successful');
      return [];
    } catch (e, stackTrace) {
      print(' Failed to get activity logs: $e');
      print('Stack trace: $stackTrace');
      return [];
    }
  }
}

// ============================================
// DASHBOARD OVERVIEW PROVIDER
// ============================================

class DashboardOverview {
  final List<PurchaseFlowSummary> recentFlows;
  final List<ActivityLog> recentActivities;
  final Map<String, int> statusCounts;

  DashboardOverview({
    required this.recentFlows,
    required this.recentActivities,
    required this.statusCounts,
  });
}

final dashboardOverviewProvider =
    FutureProvider.autoDispose<DashboardOverview>((ref) async {
  final apiService = ApiService();

  try {
    final response = await apiService.get(ApiEndpoints.dashboardOverview);

    if (response.success && response.data != null) {
      final data = response.data as Map<String, dynamic>;

      return DashboardOverview(
        recentFlows: (data['recent_flows'] as List<dynamic>?)
                ?.map((e) => PurchaseFlowSummary.fromJson(e))
                .toList() ??
            [],
        recentActivities: (data['recent_activities'] as List<dynamic>?)
                ?.map((e) => ActivityLog.fromJson(e))
                .toList() ??
            [],
        statusCounts: Map<String, int>.from(data['status_counts'] ?? {}),
      );
    }

    return DashboardOverview(
      recentFlows: [],
      recentActivities: [],
      statusCounts: {},
    );
  } catch (e) {
    throw Exception('Failed to load dashboard overview: $e');
  }
});

// ============================================
// PURCHASE FLOW SUMMARY PROVIDER
// ============================================

final purchaseFlowSummaryProvider = FutureProvider.autoDispose
    .family<List<PurchaseFlowSummary>, PurchaseFlowFilterParams>(
        (ref, params) async {
  final repository = ref.read(trackingRepositoryProvider);

  return await repository.getPurchaseFlowSummary(
    divisionId: params.divisionId,
    processingType: params.processingType,
    overallStatus: params.overallStatus,
    fromDate: params.fromDate,
    toDate: params.toDate,
    search: params.search,
  );
});

class PurchaseFlowFilterParams {
  final String? divisionId;
  final String? processingType;
  final String? overallStatus;
  final DateTime? fromDate;
  final DateTime? toDate;
  final String? search;

  PurchaseFlowFilterParams({
    this.divisionId,
    this.processingType,
    this.overallStatus,
    this.fromDate,
    this.toDate,
    this.search,
  });

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is PurchaseFlowFilterParams &&
          runtimeType == other.runtimeType &&
          divisionId == other.divisionId &&
          processingType == other.processingType &&
          overallStatus == other.overallStatus &&
          fromDate == other.fromDate &&
          toDate == other.toDate &&
          search == other.search;

  @override
  int get hashCode =>
      divisionId.hashCode ^
      processingType.hashCode ^
      overallStatus.hashCode ^
      fromDate.hashCode ^
      toDate.hashCode ^
      search.hashCode;
}

// ============================================
// ITEM TRACKING SUMMARY PROVIDER
// ============================================

final itemTrackingSummaryProvider =
    FutureProvider.autoDispose<Map<String, int>>((ref) async {
  final repository = ref.read(trackingRepositoryProvider);

  try {
    final items = await repository.getAllItemTracking();

    return {
      'total': items.length,
      'requested': items.where((i) => i.currentStage == 'requested').length,
      'ordered': items.where((i) => i.currentStage == 'ordered').length,
      'shipped': items.where((i) => i.currentStage == 'shipped').length,
      'received': items.where((i) => i.currentStage == 'received').length,
      'in_stock': items.where((i) => i.currentStage == 'in_stock').length,
      'complete': items.where((i) => i.isComplete).length,
    };
  } catch (e) {
    return {};
  }
});

// ============================================
// PERFORMANCE METRICS PROVIDER
// ============================================

class PerformanceMetrics {
  final double avgProcessingTime;
  final double completionRate;
  final int totalTransactions;
  final Map<String, dynamic> trends;

  PerformanceMetrics({
    required this.avgProcessingTime,
    required this.completionRate,
    required this.totalTransactions,
    required this.trends,
  });

  factory PerformanceMetrics.fromJson(Map<String, dynamic> json) {
    return PerformanceMetrics(
      avgProcessingTime: (json['avg_processing_time'] ?? 0).toDouble(),
      completionRate: (json['completion_rate'] ?? 0).toDouble(),
      totalTransactions: json['total_transactions'] ?? 0,
      trends: Map<String, dynamic>.from(json['trends'] ?? {}),
    );
  }
}

final performanceMetricsProvider =
    FutureProvider.autoDispose<PerformanceMetrics>((ref) async {
  final apiService = ApiService();

  try {
    final response = await apiService.get(ApiEndpoints.dashboardPerformance);

    if (response.success && response.data != null) {
      return PerformanceMetrics.fromJson(response.data);
    }

    return PerformanceMetrics(
      avgProcessingTime: 0,
      completionRate: 0,
      totalTransactions: 0,
      trends: {},
    );
  } catch (e) {
    throw Exception('Failed to load performance metrics: $e');
  }
});

// ============================================
// DOCUMENT TRACKING PROVIDER
// ============================================

final documentTrackingProvider = FutureProvider.autoDispose
    .family<List<DocumentTracking>, DocumentTrackingFilterParams>(
        (ref, params) async {
  final repository = ref.read(trackingRepositoryProvider);

  return await repository.getAllDocumentTracking(
    prId: params.prId,
    poId: params.poId,
    shipmentId: params.shipmentId,
    lpbId: params.lpbId,
    documentType: params.documentType,
    currentStatus: params.currentStatus,
    fromDate: params.fromDate,
    toDate: params.toDate,
  );
});

class DocumentTrackingFilterParams {
  final String? prId;
  final String? poId;
  final String? shipmentId;
  final String? lpbId;
  final String? documentType;
  final String? currentStatus;
  final DateTime? fromDate;
  final DateTime? toDate;

  DocumentTrackingFilterParams({
    this.prId,
    this.poId,
    this.shipmentId,
    this.lpbId,
    this.documentType,
    this.currentStatus,
    this.fromDate,
    this.toDate,
  });

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is DocumentTrackingFilterParams &&
          runtimeType == other.runtimeType &&
          prId == other.prId &&
          poId == other.poId &&
          shipmentId == other.shipmentId &&
          lpbId == other.lpbId &&
          documentType == other.documentType &&
          currentStatus == other.currentStatus &&
          fromDate == other.fromDate &&
          toDate == other.toDate;

  @override
  int get hashCode =>
      prId.hashCode ^
      poId.hashCode ^
      shipmentId.hashCode ^
      lpbId.hashCode ^
      documentType.hashCode ^
      currentStatus.hashCode ^
      fromDate.hashCode ^
      toDate.hashCode;
}

// ============================================
// ACTIVITY LOG PROVIDER
// ============================================

final activityLogProvider = FutureProvider.autoDispose
    .family<List<ActivityLog>, ActivityLogFilterParams>((ref, params) async {
  final repository = ref.read(trackingRepositoryProvider);

  return await repository.getAllActivityLogs(
    userId: params.userId,
    action: params.action,
    entityType: params.entityType,
    entityId: params.entityId,
    fromDate: params.fromDate,
    toDate: params.toDate,
    search: params.search,
  );
});

class ActivityLogFilterParams {
  final String? userId;
  final String? action;
  final String? entityType;
  final String? entityId;
  final DateTime? fromDate;
  final DateTime? toDate;
  final String? search;

  ActivityLogFilterParams({
    this.userId,
    this.action,
    this.entityType,
    this.entityId,
    this.fromDate,
    this.toDate,
    this.search,
  });

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is ActivityLogFilterParams &&
          runtimeType == other.runtimeType &&
          userId == other.userId &&
          action == other.action &&
          entityType == other.entityType &&
          entityId == other.entityId &&
          fromDate == other.fromDate &&
          toDate == other.toDate &&
          search == other.search;

  @override
  int get hashCode =>
      userId.hashCode ^
      action.hashCode ^
      entityType.hashCode ^
      entityId.hashCode ^
      fromDate.hashCode ^
      toDate.hashCode ^
      search.hashCode;
}

// ============================================
// USER ACTIVITY HISTORY PROVIDER
// ============================================

final userActivityHistoryProvider = FutureProvider.autoDispose
    .family<List<ActivityLog>, String>((ref, userId) async {
  final repository = ref.read(trackingRepositoryProvider);

  return await repository.getUserActivityHistory(userId);
});

// ============================================
// ITEM TRACKING PROVIDER
// ============================================

final itemTrackingProvider = FutureProvider.autoDispose
    .family<List<ItemTracking>, ItemTrackingFilterParams>((ref, params) async {
  final repository = ref.read(trackingRepositoryProvider);

  return await repository.getAllItemTracking(
    productId: params.productId,
    categoryId: params.categoryId,
    currentStage: params.currentStage,
    isComplete: params.isComplete,
    search: params.search,
  );
});

class ItemTrackingFilterParams {
  final String? productId;
  final String? categoryId;
  final String? currentStage;
  final bool? isComplete;
  final String? search;

  ItemTrackingFilterParams({
    this.productId,
    this.categoryId,
    this.currentStage,
    this.isComplete,
    this.search,
  });

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is ItemTrackingFilterParams &&
          runtimeType == other.runtimeType &&
          productId == other.productId &&
          categoryId == other.categoryId &&
          currentStage == other.currentStage &&
          isComplete == other.isComplete &&
          search == other.search;

  @override
  int get hashCode =>
      productId.hashCode ^
      categoryId.hashCode ^
      currentStage.hashCode ^
      isComplete.hashCode ^
      search.hashCode;
}
