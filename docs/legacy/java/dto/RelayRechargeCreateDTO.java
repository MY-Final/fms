package com.myfinal.fms.relay.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Digits;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record RelayRechargeCreateDTO(
        @NotBlank(message = "请选择或输入上游平台")
        @Size(max = 100, message = "上游平台最多 100 个字符") String platform,
        @Size(max = 128, message = "账号或分组最多 128 个字符") String accountLabel,
        @NotNull(message = "请输入实付金额")
        @DecimalMin(value = "0.01", message = "实付金额必须大于 0")
        @Digits(integer = 10, fraction = 2, message = "实付金额最多 10 位整数、2 位小数") BigDecimal amount,
        @DecimalMin(value = "0.01", message = "到账额度必须大于 0")
        @Digits(integer = 10, fraction = 2, message = "到账额度最多 10 位整数、2 位小数") BigDecimal creditAmount,
        @Size(max = 8, message = "到账币种最多 8 个字符") String creditCurrency,
        @NotNull(message = "请选择充值时间") LocalDateTime paidTime,
        @Size(max = 32, message = "支付方式最多 32 个字符") String paymentChannel,
        @Size(max = 64, message = "订单号最多 64 个字符") String transactionNo,
        @Size(max = 16, message = "充值状态不合法") String status,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
