module main;
  reg [8*32:1] name;
  integer count;
  initial begin
    count = $fscanf(32'h8000_0000, "%s", name);
    $display("hello %0s", name);
  end
endmodule
