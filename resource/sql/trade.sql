-- auto-generated definition
create table c2c_ads
(
    id            bigint unsigned auto_increment
        primary key,
    member_id     bigint unsigned                          null,
    side          tinyint        default 0                 not null comment '挂单方向 1买单 2卖单',
    currency      varchar(32)    default ''                not null comment '虚拟币',
    currency_fiat varchar(32)    default ''                not null comment '法币',
    price         decimal(18, 8) default 0.00000000        not null comment '币单价',
    total         decimal(18, 8) default 0.00000000        not null comment '币总数',
    remain        decimal(18, 8) default 0.00000000        not null comment '币剩余数',
    frozen        decimal(18, 8) default 0.00000000        not null comment '币冻结数',
    min_count     decimal(18, 8) default 0.00000000        not null comment '最小交易数量',
    max_count     decimal(18, 8) default 0.00000000        not null comment '最大交易数量',
    status        tinyint        default 0                 not null comment '1上架 2下架 3已完成 4异常',
    pay_methods   json                                     null comment '可支付方式',
    created_at    timestamp      default CURRENT_TIMESTAMP not null,
    updated_at    timestamp      default CURRENT_TIMESTAMP null on update CURRENT_TIMESTAMP
)
    comment 'c2c ads' charset = utf8mb4;

create index index_buy
    on c2c_ads (price asc, updated_at desc);

create index index_member_id
    on c2c_ads (member_id);

create index index_sell
    on c2c_ads (price desc, updated_at desc);



-- auto-generated definition
create table c2c_order
(
    id              bigint unsigned auto_increment
        primary key,
    ads_id          bigint unsigned                           null,
    order_id        varchar(128)                              null,
    buyer_id        bigint unsigned                           null,
    seller_id       bigint unsigned                           null,
    currency        varchar(32)     default ''                not null comment '虚拟币',
    currency_fiat   varchar(32)     default ''                not null comment '法币',
    price           decimal(18, 8)  default 0.00000000        not null comment '成交单价',
    total           decimal(18, 8)  default 0.00000000        not null comment '成交总数',
    total_price     decimal(18, 8)  default 0.00000000        not null comment '成交总价',
    pay_method      varchar(64)     default ''                not null comment '支付方式',
    status          tinyint         default 0                 not null comment '0未处理  1已处理 2法币支付 3虚拟币放行 4已取消 5申诉',
    pay_time        bigint unsigned default '0'               not null comment '买家支付时间',
    pay_timeout     bigint unsigned default '0'               not null comment '买家支付截止时间',
    pay_certificate varchar(128)    default ''                not null comment '支付凭证',
    confirm_time    bigint unsigned default '0'               not null comment '卖家确认时间',
    confirm_timeout bigint unsigned default '0'               not null comment '卖家确认截止时间',
    finish_time     bigint unsigned default '0'               not null comment '订单完成时间',
    cancel_time     bigint unsigned default '0'               not null,
    cancel_reason   varchar(128)    default ''                not null,
    appeal_time     bigint unsigned default '0'               not null comment '申诉时间',
    appeal_reason   varchar(128)    default ''                not null comment '申诉理由',
    appeal_result   varchar(128)    default ''                not null comment '申诉结果',
    created_at      timestamp       default CURRENT_TIMESTAMP not null,
    updated_at      timestamp       default CURRENT_TIMESTAMP not null on update CURRENT_TIMESTAMP,
    constraint order_id
        unique (order_id)
)
    comment 'c2c order' charset = utf8mb4;

