import java.util.*;

public class Main {
    public static void main(String[] args) {
        Map<Integer, Integer> squares = new HashMap<>();
        for (int i = 0; i < 100000; i++) squares.put(i, i * i);
        System.out.println(squares.size());
    }
}
