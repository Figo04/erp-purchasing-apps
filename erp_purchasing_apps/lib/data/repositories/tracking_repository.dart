import 'package:erp_purchasing_apps/core/service/api_service.dart';
import 'package:erp_purchasing_apps/core/constants/api_constants.dart';
import 'package:erp_purchasing_apps/data/models/tracking_model.dart';

class TrackingRepository {
  final ApiService _apiService = ApiService();

  // ============================================
  // DOCUMENT TRACKING
  // ============================================

  Future<List<DocumentTracking>> getAllDocumentTracking({
    String? prId,
    String? poId,
    String? shipmentId,
    String? lpbId,
    String? documentType,
    String? currentStatus,
    DateTime? fromDate,
    DateTime? toDate,
  }) async {
    try {
      final queryParams = <String, dynamic>{};

      if (prId != null) queryParams['pr_id'] = prId;
      if (poId != null) queryParams['po_id'] = poId;
      if (shipmentId != null) queryParams['shipment_id'] = shipmentId;
      if (lpbId != null) queryParams['lpb_id'] = lpbId;
      if (documentType != null) queryParams['document_type'] = documentType;
      if (currentStatus != null) queryParams['current_status'] = currentStatus;
      if (fromDate != null) {
        queryParams['from_date'] = fromDate.toIso8601String().split('T')[0];
      }
      if (toDate != null) {
        queryParams['to_date'] = toDate.toIso8601String().split('T')[0];
      }

      final response = await _apiService.get(
        ApiEndpoints.documentTracking,
        queryParameters: queryParams,
      );

      if (response.success && response.data != null && response.data is List) {
        final List<dynamic> dataList = response.data as List<dynamic>;
        return dataList.map((json) => DocumentTracking.fromJson(json)).toList();
      }

      return [];
    } catch (e, stackTrace) {
      print(' Failed to get document tracking: $e');
      print('Stack trace: $stackTrace');
      return []; // Return empty list instead of throwing
    }
  }

  // ============================================
  // ACTIVITY LOG
  // ============================================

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

      print(' [ActivityLog] Fetching with params: $queryParams');

      final response = await _apiService.get(
        ApiEndpoints.activityLogs,
        queryParameters: queryParams,
      );

      print(
          ' [ActivityLog] Response success: ${response.success}, data: ${response.data?.runtimeType}');

      if (response.success) {
        if (response.data == null) {
          print(' [ActivityLog] Data is null from backend');
          return [];
        }

        if (response.data is! List) {
          print(
              ' [ActivityLog] Data is not a List: ${response.data.runtimeType}');
          return [];
        }

        final List<dynamic> dataList = response.data as List<dynamic>;

        if (dataList.isEmpty) {
          print(' [ActivityLog] Empty list returned');
          return [];
        }

        print(' [ActivityLog] Parsing ${dataList.length} items');

        final logs = <ActivityLog>[];
        for (var i = 0; i < dataList.length; i++) {
          try {
            if (dataList[i] != null) {
              logs.add(ActivityLog.fromJson(dataList[i]));
            } else {
              print(' [ActivityLog] Null item at index $i');
            }
          } catch (e) {
            print(' [ActivityLog] Failed to parse item $i: $e');
          }
        }

        print(' [ActivityLog] Successfully parsed ${logs.length} logs');
        return logs;
      }

      print(' [ActivityLog] Request not successful');
      return [];
    } catch (e, stackTrace) {
      print(' [ActivityLog] Exception: $e');
      print('Stack trace: $stackTrace');
      return [];
    }
  }

  Future<List<ActivityLog>> getUserActivityHistory(
    String userId, {
    int limit = 100,
  }) async {
    try {
      final response = await _apiService.get(
        ApiEndpoints.userActivityHistory(userId),
        queryParameters: {'limit': limit.toString()},
      );

      if (response.success && response.data != null && response.data is List) {
        final List<dynamic> dataList = response.data as List<dynamic>;
        return dataList.map((json) => ActivityLog.fromJson(json)).toList();
      }

      return [];
    } catch (e, stackTrace) {
      print(' Failed to get user activity history: $e');
      print('Stack trace: $stackTrace');
      return [];
    }
  }

  // ============================================
  // ITEM TRACKING
  // ============================================

  Future<List<ItemTracking>> getAllItemTracking({
    String? productId,
    String? categoryId,
    String? currentStage,
    bool? isComplete,
    String? search,
  }) async {
    try {
      final queryParams = <String, dynamic>{};

      if (productId != null) queryParams['product_id'] = productId;
      if (categoryId != null) queryParams['category_id'] = categoryId;
      if (currentStage != null) queryParams['current_stage'] = currentStage;
      if (isComplete != null) {
        queryParams['is_complete'] = isComplete.toString();
      }
      if (search != null) queryParams['search'] = search;

      final response = await _apiService.get(
        ApiEndpoints.itemTracking,
        queryParameters: queryParams,
      );

      if (response.success && response.data != null && response.data is List) {
        final List<dynamic> dataList = response.data as List<dynamic>;
        return dataList.map((json) => ItemTracking.fromJson(json)).toList();
      }

      return [];
    } catch (e, stackTrace) {
      print(' Failed to get item tracking: $e');
      print('Stack trace: $stackTrace');
      return [];
    }
  }

  // ============================================
  // PURCHASE FLOW SUMMARY
  // ============================================

  Future<List<PurchaseFlowSummary>> getPurchaseFlowSummary({
    String? divisionId,
    String? processingType,
    String? overallStatus,
    DateTime? fromDate,
    DateTime? toDate,
    String? search,
  }) async {
    try {
      final queryParams = <String, dynamic>{};

      if (divisionId != null) queryParams['division_id'] = divisionId;
      if (processingType != null) {
        queryParams['processing_type'] = processingType;
      }
      if (overallStatus != null) queryParams['overall_status'] = overallStatus;
      if (fromDate != null) {
        queryParams['from_date'] = fromDate.toIso8601String().split('T')[0];
      }
      if (toDate != null) {
        queryParams['to_date'] = toDate.toIso8601String().split('T')[0];
      }
      if (search != null) queryParams['search'] = search;

      final response = await _apiService.get(
        ApiEndpoints.purchaseFlowSummary,
        queryParameters: queryParams,
      );

      if (response.success && response.data != null && response.data is List) {
        final List<dynamic> dataList = response.data as List<dynamic>;
        return dataList
            .map((json) => PurchaseFlowSummary.fromJson(json))
            .toList();
      }

      return [];
    } catch (e, stackTrace) {
      print(' Failed to get purchase flow summary: $e');
      print('Stack trace: $stackTrace');
      return [];
    }
  }
}
