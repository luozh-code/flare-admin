alter table oteldemo.pattern_match_result
    add invoke_time timestamp default now() not null;

alter table oteldemo.pattern_match_result
    add analyse_time timestamp default now() not null;