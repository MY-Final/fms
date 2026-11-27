package com.myfinal.fms.bill.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

public record BillItemUpdateDTO(
        @NotBlank(message = "账单名称不能为空")
        @Size(max = 100, message = "账单名称最多 100 个字符") String name,
        @Size(max = 32, message = "账单分类不合法") String category,
        @DecimalMin(value = "0", message = "金额不能为负数") BigDecimal amount,
        @Size(max = 16, message = "周期不合法") String cycle,
        @NotNull(message = "下次到期日不能为空") LocalDate nextDueDate,
        @Min(value = 0, message = "提醒天数不能为负数")
        @Max(value = 60, message = "提醒天数最多 60 天") Integer remindDays,
        Boolean autoPay,
        @Size(max = 32, message = "缴费方式不合法") String paymentChannel,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
