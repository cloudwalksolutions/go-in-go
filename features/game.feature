
Feature: Server Communication

  @error
  Scenario: Connect to websocket and ask for non-existing game code
    Given I connect to the server as "player1"
    When I send the following message:
      """
      {
        "action": "joinGame",
        "payload": {
          "code": 111111
        }
      }
      """
    Then I should receive the error message "game not found"


  @success
  Scenario: Connect to websocket and ask for game code
    Given I connect to the server as "player1"
    When I send the following message:
      """
      {
        "action": "createGame"
      }
      """
    Then I should receive a game code

    Then I connect to the server as "player2"
    When I send the following message:
      """
      {
        "action": "joinGame",
        "payload": {
          "code": ${gameCode}
        }
      }
      """
    Then I should receive a successful match response

    Then I connect to the server as "player1"
    Then I should receive a successful match response


