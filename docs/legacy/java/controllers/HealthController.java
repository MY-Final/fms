package com.myfinal.fms.common.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import com.myfinal.fms.common.api.ApiResult;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import javax.sql.DataSource;
import java.sql.Connection;
import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * 健康检查：GET /api/v1/health
 * 用于确认应用能否启动、数据库是否连得通，不需要登录。
 */
@Slf4j
@Tag(name = "健康检查", description = "服务与数据库健康状态")
@RestController
@RequestMapping("/api/v1/health")
@RequiredArgsConstructor
public class HealthController {

    private static final DateTimeFormatter TIME_FORMAT = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss");

    private final DataSource dataSource;

    @Value("${spring.application.name:fms}")
    private String applicationName;

    @GetMapping
    public ApiResult<Map<String, Object>> health() {
        String db = checkDb();
        Map<String, Object> data = new LinkedHashMap<>();
        data.put("app", applicationName);
        data.put("status", "UP".equals(db) ? "UP" : "DOWN");
        data.put("db", db);
        data.put("time", LocalDateTime.now().format(TIME_FORMAT));
        return ApiResult.ok(data);
    }

    private String checkDb() {
        try (Connection conn = dataSource.getConnection()) {
            return conn.isValid(2) ? "UP" : "DOWN";
        } catch (Exception e) {
            log.warn("健康检查：数据库连接失败 - {}", e.getMessage());
            return "DOWN";
        }
    }
}
